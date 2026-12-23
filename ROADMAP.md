# Roadmap

What's planned for Stoots, release by release. Finished items come off this list as the [changelog](CHANGELOG.md) records them. "Upstream #N" is the matching GoToSocial issue, for checking whether a later merge already brings a fix. Every item has a release; one can move to another if plans change, and the changelog says so.

## 0.3: Safety, federation reliability and bug fixes

- [ ] Defederating a server also rejects and drops follow requests from it (upstream #3256)
- [ ] Refresh a remote server's keys when its signatures stop checking out, so servers that rotated keys keep federating (upstream #3197)
- [ ] Find and fix outgoing federation stalling or stopping (upstream #4309)
- [ ] Home timeline only shows replies between people you follow (upstream #3783)
- [ ] "Forgot password" reset by email (upstream #263)
- [ ] A `stoots migrate check` command that reports what a moving GoToSocial server will keep and change before the switch
- [ ] Boost notifications aren't sent (upstream #3508)
- [ ] Account stats reset or show the wrong follower, following and post counts (upstream #3094)
- [ ] A user's RSS feed is empty although they have public posts (upstream #4664)
- [ ] Malformed `Accept` for follows from Juick (upstream #3268)
- [ ] Floods of duplicate key errors in the Postgres log (upstream #1744)
- [ ] PKCE for OAuth sign-ins, and other OAuth hardening (upstream #2225, #2232)
- [ ] Screen and approve servers before fully federating with them (upstream #515)

## 0.4: Our own module path and a bundled web app

- [ ] Our own Go module path, `code.stuxie.dev/stoots`, in place of `code.superseriousbusiness.org/gotosocial`: serve the `go-import` page at code.stuxie.dev (pointing at github.com/StuxieDev/Stoots) and rename every import
- [ ] Bundle [Phanpy](https://github.com/cheeaun/phanpy) into Stoots, served by the server itself, with its credits and licence

## 0.5: Moving from Mastodon, and moving accounts

- [ ] Import a whole Mastodon server: accounts, posts, media, follows and settings
- [ ] Backfill a remote account's older posts from its outbox (upstream #266)
- [ ] A way for people to remove their own account (upstream #4429)
- [ ] Unsuspend an account (upstream #3539)
- [ ] Heal federation after a server's host or keys changed (upstream #3264)

## 0.6: Moving from Akkoma and Pleroma, and merging GoToSocial servers

- [ ] Import a whole Akkoma or Pleroma server
- [ ] Import accounts from a GoToSocial server into an existing Stoots server (merging two servers)

## 0.7: Moving from Misskey, Sharkey and Iceshrimp

- [ ] Import a whole Misskey, Sharkey or Iceshrimp server

## 0.8: Everyday features and hosting

- [ ] Local-only posting from apps, not just the settings panel (upstream #3309)
- [ ] See whether a post of yours reached other servers (upstream #2295)
- [ ] A "copy link" / share button beside the handle on profiles (upstream #3648)
- [ ] The avatar in the webfinger response (upstream #4286)
- [ ] A `sitemap.xml` for public profiles and posts (upstream #4789)
- [ ] Track the media cache's size so the disk doesn't fill up (upstream #1997)
- [ ] Email over SMTPS (implicit TLS), not just STARTTLS (upstream #3372)
- [ ] Path-style S3 bucket access, for MinIO and similar (upstream #4785)

## 0.9: Stoots' own web app

- [ ] Stoots' own web app in Phanpy's place, for reading timelines, posting and notifications, served by the server itself (today you use any Mastodon-compatible app separately)
- [ ] Sign in to it the same way as the settings panel, including single sign-on (OIDC)
- [ ] Works well on phones, installs as an app, and follows the server's theme

## 0.10: Making it our own

- [ ] Replace inherited code area by area with Stoots' own, starting with the web pages and settings panel
- [ ] Our own documentation, rewritten rather than adapted

## Not planned

- Support for 32-bit systems or OpenBSD

## Leo's own tasks

Nothing right now.
