// Stoots
// Copyright (C) StuxieDev hello@stuxie.dev
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// Package relme verifies profile field links the way Mastodon does:
// a field whose value is a link to a page that links back to the
// profile with rel="me" is verified, and gets a check mark.
package relme

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"code.superseriousbusiness.org/gopkg/log"
	"code.superseriousbusiness.org/gotosocial/internal/db"
	"code.superseriousbusiness.org/gotosocial/internal/gtscontext"
	"code.superseriousbusiness.org/gotosocial/internal/gtsmodel"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	// maxBody is how much of a linked page is read
	// when looking for the link back. Pages that
	// put their rel="me" links further down than
	// this aren't verified.
	maxBody = 1 << 20 // 1 MiB

	// timeout for fetching one linked page.
	timeout = 15 * time.Second
)

// Client is the HTTP client pages are fetched
// with: the server's own httpclient, which keeps
// requests away from private and reserved addresses.
type Client interface {
	Do(*http.Request) (*http.Response, error)
}

// Verifier checks profile field links.
type Verifier struct {
	client    Client
	userAgent string
}

// New returns a Verifier that fetches pages with
// the given client, sending the given user agent.
func New(client Client, userAgent string) *Verifier {
	return &Verifier{client: client, userAgent: userAgent}
}

// FieldURL returns the link a field value holds, if the
// value is nothing but one http(s) link. It takes either
// a plain value ("https://example.org/me") or a field's
// HTML, as other servers send it (one <a href> element,
// whatever text is inside it).
func FieldURL(value string) (*url.URL, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, false
	}

	if !strings.Contains(value, "<") {
		return parseLink(value)
	}

	nodes, err := html.ParseFragment(strings.NewReader(value), &html.Node{
		Type:     html.ElementNode,
		Data:     "div",
		DataAtom: atom.Div,
	})
	if err != nil {
		return nil, false
	}

	// The value must be exactly one link,
	// with nothing but whitespace around it.
	var href string
	links := 0
	for _, n := range nodes {
		switch {
		case n.Type == html.ElementNode && n.Data == "a":
			links++
			href = attr(n, "href")
		case n.Type == html.TextNode && strings.TrimSpace(n.Data) == "":
		default:
			return nil, false
		}
	}
	if links != 1 {
		return nil, false
	}
	return parseLink(href)
}

// parseLink parses an absolute http(s) link.
func parseLink(s string) (*url.URL, bool) {
	if strings.ContainsAny(s, " \t\r\n") {
		return nil, false
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.User != nil {
		return nil, false
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, false
	}
	return u, true
}

// Verify fetches the page at link and reports whether
// it links back to the account with rel="me", to either
// its profile page (account.URL) or its ActivityPub id
// (account.URI).
func (v *Verifier) Verify(ctx context.Context, account *gtsmodel.Account, link *url.URL) bool {
	targets := Targets(account)
	if len(targets) == 0 {
		return false
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// One try only: a page that's down now
	// gets checked again the next time the
	// profile is saved or refreshed.
	ctx = gtscontext.SetFastFail(ctx)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "text/html, application/xhtml+xml;q=0.9")
	req.Header.Set("User-Agent", v.userAgent)

	rsp, err := v.client.Do(req)
	if err != nil {
		log.Debugf(ctx, "couldn't fetch %s to verify a profile link: %v", link, err)
		return false
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		log.Debugf(ctx, "fetching %s to verify a profile link: %s", link, rsp.Status)
		return false
	}

	if ct := strings.ToLower(rsp.Header.Get("Content-Type")); ct != "" &&
		!strings.Contains(ct, "html") {
		return false
	}

	// Links on the page are relative
	// to wherever redirects ended up.
	base := link
	if rsp.Request != nil && rsp.Request.URL != nil {
		base = rsp.Request.URL
	}

	return LinksBack(io.LimitReader(rsp.Body, maxBody), base, targets)
}

// LinksBack reports whether the HTML page in r has an
// <a> or <link> element with rel="me" whose href,
// resolved against base, is one of targets (as made
// by normalize).
func LinksBack(r io.Reader, base *url.URL, targets map[string]struct{}) bool {
	z := html.NewTokenizer(r)
	for {
		switch z.Next() {
		case html.ErrorToken:
			// End of the page (or of
			// what we read of it).
			return false

		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			if tok.Data != "a" && tok.Data != "link" {
				continue
			}

			var rel, href string
			for _, a := range tok.Attr {
				switch strings.ToLower(a.Key) {
				case "rel":
					rel = a.Val
				case "href":
					href = a.Val
				}
			}
			if href == "" || !hasMe(rel) {
				continue
			}

			u, err := base.Parse(strings.TrimSpace(href))
			if err != nil {
				continue
			}
			if _, ok := targets[normalize(u)]; ok {
				return true
			}
		}
	}
}

// Targets returns the forms of an account's
// addresses LinksBack matches against.
func Targets(account *gtsmodel.Account) map[string]struct{} {
	targets := make(map[string]struct{}, 2)
	for _, t := range []string{account.URL, account.URI} {
		if u, err := url.Parse(t); err == nil && u.Host != "" {
			targets[normalize(u)] = struct{}{}
		}
	}
	return targets
}

// hasMe reports whether a rel value
// includes the "me" token.
func hasMe(rel string) bool {
	for _, t := range strings.Fields(rel) {
		if strings.EqualFold(t, "me") {
			return true
		}
	}
	return false
}

// normalize puts a link in the form it's compared
// in: http and https alike, host lowercased, no
// fragment or query, and no trailing slash.
func normalize(u *url.URL) string {
	host := strings.ToLower(u.Host)
	host = strings.TrimSuffix(host, ":443")
	host = strings.TrimSuffix(host, ":80")
	return host + strings.TrimSuffix(u.EscapedPath(), "/")
}

// attr returns the value of
// a node's named attribute.
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

// VerifyFields checks the account's link fields that
// aren't verified yet, and sets VerifiedAt on those
// whose page links back. Fields that are already
// verified are left as they are. It reports whether
// any field was newly verified.
//
// A local account's fields are read from FieldsRaw,
// which holds the plain values its owner typed (in
// the same order as Fields); a remote account's from
// the field HTML its server sent.
func (v *Verifier) VerifyFields(ctx context.Context, account *gtsmodel.Account) bool {
	changed := false
	for i, field := range account.Fields {
		if field == nil || !field.VerifiedAt.IsZero() {
			continue
		}

		value := field.Value
		if i < len(account.FieldsRaw) && account.FieldsRaw[i] != nil {
			value = account.FieldsRaw[i].Value
		}

		link, ok := FieldURL(value)
		if !ok {
			continue
		}

		if v.Verify(ctx, account, link) {
			field.VerifiedAt = time.Now()
			changed = true
		}
	}
	return changed
}

// NeedsCheck reports whether any of the account's
// fields is a link that isn't verified yet.
func NeedsCheck(account *gtsmodel.Account) bool {
	for i, field := range account.Fields {
		if field == nil || !field.VerifiedAt.IsZero() {
			continue
		}
		value := field.Value
		if i < len(account.FieldsRaw) && account.FieldsRaw[i] != nil {
			value = account.FieldsRaw[i].Value
		}
		if _, ok := FieldURL(value); ok {
			return true
		}
	}
	return false
}

// CarryOver keeps the verification of fields whose
// value hasn't changed: each field in latest whose
// value matches a verified field in previous gets
// that field's VerifiedAt. A changed value has to
// be checked again.
func CarryOver(previous, latest []*gtsmodel.Field) {
	verified := make(map[string]time.Time, len(previous))
	for _, f := range previous {
		if f != nil && !f.VerifiedAt.IsZero() {
			verified[f.Value] = f.VerifiedAt
		}
	}
	if len(verified) == 0 {
		return
	}
	for _, f := range latest {
		if f == nil {
			continue
		}
		if at, ok := verified[f.Value]; ok {
			f.VerifiedAt = at
		}
	}
}

// VerifyAccount checks the unverified link fields of the
// account with the given ID and stores any that verify.
// It's meant to run in the background, after a profile
// is saved or refreshed. If the fields change while the
// pages are being fetched, the result is thrown away:
// the change will have queued a check of its own.
func (v *Verifier) VerifyAccount(ctx context.Context, database db.DB, accountID string) {
	account, err := database.GetAccountByID(gtscontext.SetBarebones(ctx), accountID)
	if err != nil {
		log.Errorf(ctx, "error getting account %s to verify its links: %v", accountID, err)
		return
	}
	if !NeedsCheck(account) {
		return
	}

	// Work on a copy: the model
	// from the db may be cached.
	checked := copyAccount(account)
	if !v.VerifyFields(ctx, checked) {
		return
	}

	latest, err := database.GetAccountByID(gtscontext.SetBarebones(ctx), accountID)
	if err != nil {
		log.Errorf(ctx, "error getting account %s to store verified links: %v", accountID, err)
		return
	}
	if !sameValues(latest.Fields, checked.Fields) {
		return
	}

	update := copyAccount(latest)
	CarryOver(checked.Fields, update.Fields)
	if err := database.UpdateAccount(ctx, update, "fields"); err != nil {
		log.Errorf(ctx, "error storing verified links of account %s: %v", accountID, err)
	}
}

// copyAccount returns a shallow copy of the
// account with its own copy of the fields.
func copyAccount(account *gtsmodel.Account) *gtsmodel.Account {
	c := new(gtsmodel.Account)
	*c = *account
	c.Fields = make([]*gtsmodel.Field, len(account.Fields))
	for i, f := range account.Fields {
		if f != nil {
			fc := *f
			c.Fields[i] = &fc
		}
	}
	return c
}

// sameValues reports whether two field
// lists hold the same names and values.
func sameValues(a, b []*gtsmodel.Field) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if (a[i] == nil) != (b[i] == nil) {
			return false
		}
		if a[i] != nil && (a[i].Name != b[i].Name || a[i].Value != b[i].Value) {
			return false
		}
	}
	return true
}
