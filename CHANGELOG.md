<p align="center"><img src="web/assets/logo.png" width="72" alt="Stoots"></p>

# Changelog

All notable changes to Stoots are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), with sections always in the order Added,
Changed, Fixed, Removed, Security, Deprecated. Stoots is **pre-stable** and uses
[Semantic Versioning](https://semver.org) on `0.x.y`; its first stable release will switch to
[Date Versioning](https://datevers.ing) (`YY.MM.DD`, the UTC release date) for good. All times UTC.

## Unreleased

### Changed

- CI is much faster: the Go tests run in 8 balanced shards side by side, with compiled packages cached, a newer push cancels the run it replaces, and releases don't rerun tests that already passed for the same files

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
