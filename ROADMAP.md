# Roadmap

What's planned for Stoots. Finished items come off this list as the [changelog](CHANGELOG.md) records them.

## 0.2: Settling in

- [ ] Accept `STOOTS_` environment variables alongside `GTS_`
- [ ] A `stoots migrate check` command that reports what a moving GoToSocial server will keep and change before the switch
- [ ] Publish the docs site at docs.stoots.stuxie.dev
- [ ] A Stoots project website on stoots.stuxie.dev

## Moving whole servers

- [ ] Import a whole Mastodon server: accounts, posts, media, follows and settings
- [ ] Import a whole Akkoma or Pleroma server
- [ ] Import a whole Misskey, Sharkey or Iceshrimp server
- [ ] Import accounts from a GoToSocial server into an existing Stoots server (merging two servers)

## Making it our own

- [ ] Replace inherited code area by area with Stoots' own, starting with the web pages and settings panel
- [ ] Our own documentation, rewritten rather than adapted
- [ ] Rename the internal Go module path

## Not planned

- A built-in posting web app (use any Mastodon-compatible client)
- Support for 32-bit systems or OpenBSD

## Leo's own tasks

- [ ] Point docs.stoots.stuxie.dev at GitHub Pages (CNAME to stuxiedev.github.io) and turn on Pages for the repo
- [ ] Make the `stoots` container package public
- [ ] Turn on private vulnerability reporting for the repo
