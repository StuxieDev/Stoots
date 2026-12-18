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

package relme_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"code.superseriousbusiness.org/gotosocial/internal/config"
	"code.superseriousbusiness.org/gotosocial/internal/gtsmodel"
	"code.superseriousbusiness.org/gotosocial/internal/relme"
)

var account = &gtsmodel.Account{
	URL: "https://social.example.org/@leo",
	URI: "https://social.example.org/users/leo",
}

// pages serves fixed HTML per URL.
type pages map[string]string

func (p pages) Do(r *http.Request) (*http.Response, error) {
	body, ok := p[r.URL.String()]
	rsp := &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": {"text/html; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}
	if !ok {
		rsp.StatusCode, rsp.Status = http.StatusNotFound, "404 Not Found"
	}
	return rsp, nil
}

func TestFieldURL(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  string
	}{
		{"https://fluxer.name/leo", "https://fluxer.name/leo"},
		{"  https://stuxie.dev/  ", "https://stuxie.dev/"},
		{"http://example.org", "http://example.org"},
		{`<a href="https://stuxie.dev" rel="nofollow noopener me"><span class="invisible">https://</span>stuxie.dev</a>`, "https://stuxie.dev"},
		{"they/them", ""},
		{"stuxie.dev", ""},
		{"see https://stuxie.dev", ""},
		{"ftp://example.org", ""},
		{"javascript:alert(1)", ""},
		{"https://user:pass@example.org", ""},
		{`<a href="https://a.example">a</a> and <a href="https://b.example">b</a>`, ""},
		{`hi <a href="https://a.example">a</a>`, ""},
	} {
		u, ok := relme.FieldURL(tc.value)
		got := ""
		if ok {
			got = u.String()
		}
		if got != tc.want {
			t.Errorf("FieldURL(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestVerify(t *testing.T) {
	v := relme.New(pages{
		"https://stuxie.dev/":        `<html><head><link rel="me" href="https://social.example.org/@leo"></head></html>`,
		"https://fluxer.name/leo":    `<p><a class="x" rel="nofollow ME" href="https://SOCIAL.example.org/users/leo/">me</a></p>`,
		"https://relative.example/":  `<a rel="me" href="//social.example.org/@leo">me</a>`,
		"https://no-rel.example/":    `<a href="https://social.example.org/@leo">me</a>`,
		"https://other.example/":     `<a rel="me" href="https://social.example.org/@someoneelse">me</a>`,
		"https://lookalike.example/": `<a rel="me" href="https://social.example.org.evil.example/@leo">me</a>`,
		"https://commented.example/": `<!-- <a rel="me" href="https://social.example.org/@leo"> -->`,
	}, "stoots-test")

	for link, want := range map[string]bool{
		"https://stuxie.dev/":        true,
		"https://fluxer.name/leo":    true,
		"https://relative.example/":  true,
		"https://no-rel.example/":    false,
		"https://other.example/":     false,
		"https://lookalike.example/": false,
		"https://commented.example/": false,
		"https://missing.example/":   false,
	} {
		u, _ := relme.FieldURL(link)
		if got := v.Verify(context.Background(), account, u); got != want {
			t.Errorf("Verify(%s) = %v, want %v", link, got, want)
		}
	}
}

func TestVerifyFields(t *testing.T) {
	v := relme.New(pages{
		"https://stuxie.dev": `<a rel="me" href="https://social.example.org/@leo">me</a>`,
	}, "stoots-test")

	earlier := time.Now().Add(-time.Hour)
	acct := *account
	acct.FieldsRaw = []*gtsmodel.Field{
		{Name: "Website", Value: "https://stuxie.dev"},
		{Name: "Pronouns", Value: "they/them"},
		{Name: "Elsewhere", Value: "https://missing.example"},
		{Name: "Kept", Value: "https://kept.example"},
	}
	acct.Fields = []*gtsmodel.Field{
		{Name: "Website", Value: `<a href="https://stuxie.dev">https://stuxie.dev</a>`},
		{Name: "Pronouns", Value: "they/them"},
		{Name: "Elsewhere", Value: `<a href="https://missing.example">https://missing.example</a>`},
		{Name: "Kept", Value: `<a href="https://kept.example">https://kept.example</a>`, VerifiedAt: earlier},
	}

	if !relme.NeedsCheck(&acct) {
		t.Fatal("NeedsCheck = false, want true")
	}
	if !v.VerifyFields(context.Background(), &acct) {
		t.Fatal("VerifyFields = false, want true")
	}
	if acct.Fields[0].VerifiedAt.IsZero() {
		t.Error("Website wasn't verified")
	}
	if !acct.Fields[1].VerifiedAt.IsZero() || !acct.Fields[2].VerifiedAt.IsZero() {
		t.Error("a field without a link back was verified")
	}
	if !acct.Fields[3].VerifiedAt.Equal(earlier) {
		t.Error("an already verified field was changed")
	}
}

func TestCarryOver(t *testing.T) {
	at := time.Now()
	previous := []*gtsmodel.Field{
		{Name: "Website", Value: "same", VerifiedAt: at},
		{Name: "Blog", Value: "old", VerifiedAt: at},
	}
	latest := []*gtsmodel.Field{
		{Name: "Website", Value: "same"},
		{Name: "Blog", Value: "new"},
	}
	relme.CarryOver(previous, latest)
	if !latest[0].VerifiedAt.Equal(at) {
		t.Error("unchanged field lost its check mark")
	}
	if !latest[1].VerifiedAt.IsZero() {
		t.Error("changed field kept its check mark")
	}
}

// counting counts the pages it's asked for.
type counting struct {
	pages
	n int
}

func (c *counting) Do(r *http.Request) (*http.Response, error) {
	c.n++
	return c.pages.Do(r)
}

func TestRecheckInterval(t *testing.T) {
	defer config.SetAccountsLinkRecheckInterval(config.GetAccountsLinkRecheckInterval())

	for _, tc := range []struct{ set, want time.Duration }{
		{0, time.Hour},
		{30 * time.Minute, time.Hour},
		{time.Hour, time.Hour},
		{6 * time.Hour, 6 * time.Hour},
		{24 * time.Hour, 24 * time.Hour},
		{48 * time.Hour, 24 * time.Hour},
	} {
		config.SetAccountsLinkRecheckInterval(tc.set)
		if got := relme.RecheckInterval(); got != tc.want {
			t.Errorf("RecheckInterval() with %v = %v, want %v", tc.set, got, tc.want)
		}
	}
}

func TestRemoteRecheckWaits(t *testing.T) {
	defer config.SetAccountsLinkRecheckInterval(config.GetAccountsLinkRecheckInterval())
	config.SetAccountsLinkRecheckInterval(time.Hour)

	client := &counting{pages: pages{}}
	v := relme.New(client, "stoots-test")

	fields := func() []*gtsmodel.Field {
		return []*gtsmodel.Field{{Name: "Website", Value: `<a href="https://late.example">https://late.example</a>`}}
	}

	remote := *account
	remote.ID = "01REMOTE"
	remote.Domain = "social.example.org"
	remote.Fields = fields()

	// The page doesn't link back yet.
	if v.VerifyFields(context.Background(), &remote) {
		t.Fatal("verified a link without a link back")
	}
	if client.n != 1 {
		t.Fatalf("fetched %d pages, want 1", client.n)
	}

	// Now it does, but the failure was within the
	// recheck interval, so it isn't fetched again.
	client.pages["https://late.example"] = `<a rel="me" href="https://social.example.org/@leo">me</a>`
	remote.Fields = fields()
	if v.VerifyFields(context.Background(), &remote) {
		t.Fatal("rechecked a remote link within the recheck interval")
	}
	if client.n != 1 {
		t.Fatalf("fetched %d pages, want still 1", client.n)
	}

	// A local account's link is checked every time.
	local := *account
	local.ID = "01LOCAL"
	local.Fields = fields()
	if !v.VerifyFields(context.Background(), &local) {
		t.Fatal("local link wasn't checked")
	}
	if client.n != 2 {
		t.Fatalf("fetched %d pages, want 2", client.n)
	}
}
