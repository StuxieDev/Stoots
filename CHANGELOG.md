<p align="center"><img src="web/assets/logo.png" width="72" alt="Stoots"></p>

# Changelog

All notable changes to Stoots are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), with sections always in the order Added,
Changed, Fixed, Removed, Security, Deprecated. Stoots is **pre-stable** and uses
[Semantic Versioning](https://semver.org) on `0.x.y`; its first stable release will switch to
[Date Versioning](https://datevers.ing) (`YY.MM.DD`, the UTC release date) for good. All times UTC.

## Unreleased

### Added

- CONTRIBUTING explains how to check the web pages and settings panel in Safari's engine (WebKit) on Windows, with GNOME Web in WSL

## v0.2.8 — 2026-12-25

### Added

- [GitHub Discussions](https://github.com/StuxieDev/Stoots/discussions) is open for questions, help setting up and chat; the README and contributing guide point to it. Bugs and feature requests still go in issues

### Changed

- The repository now has its own social preview image, and its website link points to [stoots.org](https://stoots.org)

## v0.2.7 — 2026-12-23

### Changed

- Every item on the [roadmap](ROADMAP.md) now has a release: 0.3 brings the safety and federation fixes plus the known bugs, 0.4 our own Go module path and a bundled Phanpy, 0.5 to 0.7 moving whole servers (Mastodon, then Akkoma and Pleroma plus merging GoToSocial servers, then Misskey, Sharkey and Iceshrimp), 0.8 everyday features and hosting, 0.9 Stoots' own web app and 0.10 replacing the inherited code and docs

## v0.2.6 — 2026-12-23

### Changed

- The last mentions of a sloth, left over from GoToSocial, now describe Stoots' own pictures: the maintenance page's logo description, the default avatar's description, the example image descriptions in the settings panel and the API docs. The profile bio example no longer mentions sloths

### Removed

- The tongue twister on the tag page, and "Sloth's home." from the Rain Forest theme's description

## v0.2.5 — 2026-12-23

### Removed

- The pride and trans flag emojis either side of "Powered by Stoots" in the page footer

## v0.2.4 — 2026-12-23

### Changed

- Stoots' website is now [stoots.org](https://stoots.org) and its docs [docs.stoots.org](https://docs.stoots.org). Every link Stoots shows points there: the page footer and maintenance page, the settings panel's help links, the about page, `stoots --help`, the NodeInfo homepage, the container image's `url` label, the example config and the docs themselves. The old addresses redirect to the same page on the new ones

## v0.2.3 — 2026-12-18

### Added

- The settings panel shows the green check mark beside a verified profile link, as long as the link hasn't been edited since it was saved
- An `accounts-link-recheck-interval` setting: how long to wait before checking a remote account's profile link again after it failed to verify. Between 1 and 24 hours, 6 hours by default. Local accounts' links are still checked every time their owner saves their profile

### Changed

- The user guide explains verified links (how to add a `rel="me"` link back so a profile field gets its check mark), and the federation docs describe how Stoots verifies them

## v0.2.2 — 2026-12-18

### Added

- Verified profile links: a profile field that's just a link gets a green check mark when the page it links to links back to the profile with `rel="me"`, as on Mastodon. Links are checked in the background when a profile is saved or fetched from another server, and keep their check mark while they're unchanged
- Link-only profile fields are marked `rel="me"`, so other sites and servers can verify them back

## v0.2.1 — 2026-12-10

### Added

- A single sign-on guide in the docs, with step-by-step setup for Authentik and Keycloak, admin and allowed groups, linking existing accounts and troubleshooting
- A "Beta" tag and notice on the docs, switched with `extra.beta` in `mkdocs.yml`

### Changed

- The docs use the website's colours: the pink-to-blue gradient header, and light or dark following your system setting
- CONTRIBUTING, SECURITY and the README say how we work: every bug report and feature request is welcome, security first, then bugs by severity, then features; talk to us before a pull request; AI is fine if you understand and review the result yourself; security problems go privately to hello@stuxie.dev
- The roadmap plans Stoots' own web app (it was "not planned" before)
- The OIDC settings' descriptions say Stoots, not GtS
- The moving guide and the database guide explain Postgres' `pg_trgm` extension and the slow first start while search indexes build, which before were only in the 0.2.0 release notes

### Fixed

- Releases reuse the passing CI run for the same files more reliably: GitHub's list of successful runs can lag behind, so the check now reads the full list and looks again for up to a minute
- The release's binary archives build again: the licence bundling script needs bash, and the workflow ran it with sh
- Upgrading on Postgres no longer fails when `pg_trgm` was already enabled in the database (for example by an admin ahead of the upgrade)

## v0.2.0 — 2026-12-02

Brings in GoToSocial's work since the 0.22 branch point. **Before upgrading:** back up your database. On Postgres, the new search needs the `pg_trgm` extension (part of the standard Postgres contrib modules and the official image), and the first start builds search indexes, which can take a while on a big server.

### Added

- `STOOTS_` environment variables: `STOOTS_HOST` sets `host`, and so on. GoToSocial's `GTS_` names still work, `STOOTS_` wins when both are set, and Stoots logs the `GTS_` ones it finds so you can rename them
- Much better search on SQLite and Postgres, using full-text search indexes
- Relay actors: admins can run local relay accounts, with settings panel pages, matchers, moderation and profile pages for them
- Removing someone from your followers (`/api/v1/accounts/{id}/remove_from_followers`)
- `database-transfer`, a tool for moving a server between SQLite and Postgres
- Incoming posts written in Markdown are shown properly, and `Link` attachments are stored and shown
- PeerTube videos can be fetched, with a link to the video
- `blocks_count` in the account source API, and an API for getting several accounts at once
- A notifications timeline cache

### Changed

- The page footer says "Powered by Stoots" and links to the Stoots website (stoots.stuxie.dev), with a separate "Source code" link to the code, which every page keeps offering as the AGPL asks
- The docs and examples use `STOOTS_` variables, and the moving guide explains how to tidy up onto `/stoots/storage`
- The web server no longer uses the gin framework (upstream's replacement), with fewer database lookups when federating
- `account-domain` no longer has GoToSocial's subdomain limitation
- Logging: levelled CLI output goes to stderr, and logging behaviour follows the configuration
- Updated dependencies
- CI is much faster: the Go tests run in 8 balanced shards side by side, with compiled packages cached, a newer push cancels the run it replaces, and releases don't rerun tests that already passed for the same files

### Fixed

- Interaction requests: approving boost requests, side effects of accepted like and boost requests, pending interactions on the web, getting requests by post, and replying to your own post while it awaits approval
- Domain matching with ports and IP addresses, and IPv6 prefixes in trusted proxies and Let's Encrypt
- S3 presigned URLs include the key prefix
- Panics: waiting on media could deadlock, and panic recovery
- Expired remote polls showing as votable, polls closing, poll option names with HTML
- Notifications for old posts that arrive late, status stubbing, attachments of deleted posts
- Ogg audio uses `audio/ogg` and `.oga`
- Emojis still processing aren't returned by the API; thumbnail sizes after reprocessing
- The outgoing HTTP proxy setting, report filtering, undeliverable instances on Postgres, pre blocks losing spaces, error pages' status codes

### Security

- Settings-panel sign-in checks are stricter about the session's user

## v0.1.1 — 2026-12-01

### Fixed

- Bluesky accounts bridged by Bridgy Fed (such as `@stuxie.dev@bsky.brid.gy`) can be found and followed. Accounts and posts may now have URLs on another host than their ActivityPub ID; only the ID and the address they were fetched from have to match. Those other-host URLs aren't stored, mentions of an account without a stored URL link to its URI, and a database migration removes stored URLs that duplicate the URI or sit on another host

## v0.1.0 — 2026-12-01

The first Stoots release: a new name, logo and home, and an easy one-way move for GoToSocial servers.

### Added

- The Stoots name, logo and six default avatars, in StuxieDev's pink-to-blue colours
- Moving from GoToSocial: `GTS_` settings, `config.yaml`, the database and the default Postgres name all work unchanged, and Stoots uses GoToSocial's old `/gotosocial/storage` folders when its own are empty
- A "Moving to Stoots" guide, for GoToSocial and for Mastodon, Akkoma, Misskey and other servers
- Searching for an account by a webfinger alias (such as a vanity handle) now finds the real account. The alias is only accepted when a second lookup confirms the real account under its own name, and the account's own name agrees
- A self-contained container image, `ghcr.io/stuxiedev/stoots`, for amd64 and arm64, and binary archives for Linux and FreeBSD on each release
- GitHub workflows: tests on every push and pull request, releases from `main`, a `staging` image from `staging`, and the docs site
- A roadmap, a Code of Conduct, a security policy and a notice file

### Changed

- The program is now `stoots` (`cmd/stoots`), and its help, error messages and emails say Stoots
- Other servers see the software as `stoots` in NodeInfo, `stoots/<version>` as the user agent and `stoots` in the `Server` header
- New default folders: `/stoots/storage` and `/stoots/storage/certs`
- The settings panel's sign-in cookie and saved state have new names, so everyone signs in to it again once
- Metrics are named `stoots.*` instead of `gotosocial.*`; the example Grafana dashboard matches
- Web pages, the settings panel, the docs and the API reference link to Stoots' own docs and repository

### Removed

- The previous project's sloth artwork, its project files, CI, release config and snapshot script
- The Chinese translation of the docs, which described the previous project; the docs are English only for now
- The link to a hosted web client run by the previous project
