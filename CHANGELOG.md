# Changelog

All notable changes to **StuxieDev's GoToSocial fork** are documented here. The changes GoToSocial itself makes are in
[GoToSocial's releases](https://codeberg.org/superseriousbusiness/gotosocial/releases); this file only covers what the
fork adds on top. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The fork's version
is always the GoToSocial release it's based on, so it follows GoToSocial's own versioning: **pre-stable**
[Semantic Versioning](https://semver.org) on `0.x.y` for now. All times UTC.

## Unreleased

### Added

- A GitHub Actions workflow that builds the fork's Docker image, `ghcr.io/stuxiedev/gotosocial:<version>`: GoToSocial's
  official image for the same version with its `gotosocial` program replaced by the fork's, after running the alias
  tests.

## v0.22.3 — 2026-11-28

Based on GoToSocial **v0.22.3**.

### Added

- Remote accounts can be found by a webfinger alias. When a lookup for `acct:alias@example.org` answers with another
  account (`acct:real@example.org`), as Mastodon allows, the fork webfingers the returned account too and accepts it
  when that lookup names the same account at the same ActivityPub URI. Searching `@alias@example.org` then finds
  `@real@example.org`, and an account already stored under its real name is reused rather than duplicated. GoToSocial
  itself rejects these lookups ("response username does not match input").
