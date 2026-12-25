<!--overview-start-->
<p align="center"><img src="https://github.com/StuxieDev/Stoots/raw/main/web/assets/logo.png" width="120" alt="Stoots logo"></p>

# Stoots <!-- omit in toc -->

**Stoots** is a fast, light, safety-focused [ActivityPub](https://activitypub.rocks/) social network server, written in Go. Run your own corner of the [Fediverse](https://en.wikipedia.org/wiki/Fediverse) and talk with people on Mastodon, Akkoma, Misskey, Pixelfed and every other server that speaks ActivityPub.

Stoots is made by [StuxieDev](https://stuxie.dev). It's a **hard fork of [GoToSocial](https://gotosocial.org)** (you may also see it called a "spite fork"), and [Phanpy](https://github.com/cheeaun/phanpy) is being bundled in as its web app. The original work belongs to their developers: see [Where Stoots comes from](#where-stoots-comes-from).

- **Docs:** [docs.stoots.org](https://docs.stoots.org)
- **Moving from GoToSocial or another server?** See [Moving to Stoots](https://docs.stoots.org/getting_started/migrating/).
- **Bugs and ideas:** [GitHub issues](https://github.com/StuxieDev/Stoots/issues)
- **Questions, help and chat:** [GitHub Discussions](https://github.com/StuxieDev/Stoots/discussions)
<!--overview-end-->

## Contents <!-- omit in toc -->

- [What is Stoots?](#what-is-stoots)
- [Where Stoots comes from](#where-stoots-comes-from)
- [Features](#features)
- [Moving to Stoots](#moving-to-stoots)
- [Installing Stoots](#installing-stoots)
- [Planning](#planning)
- [Contributing](#contributing)
- [Versioning](#versioning)
- [Licence](#licence)

<!--body-1-start-->
## What is Stoots?

Stoots gives you a lightweight, customisable and safety-focused way into the Fediverse. If you've used something like Twitter or Tumblr, it will feel familiar: you follow people and have followers, you post things people can favourite, reply to and boost, and you scroll through posts from people you follow on a timeline.

**Stoots doesn't use recommendation algorithms or collect data about you.** Your timeline is in order: whatever's at the top has *just been posted*, not picked to keep you scrolling.

Stoots is built for many small, friendly, specialist servers where people feel at home, rather than a few huge ones where your voice gets lost.

### Federation

Because Stoots speaks ActivityPub, you can talk not just with people on your own server but with people all over the Fediverse. Your data lives on your server and is shared, as you choose, across a web of servers run by other people. Your server has its own rules and culture, and you'll probably get to know your admins, or be one yourself.

## Where Stoots comes from

Stoots stands on two other projects:

- **[GoToSocial](https://gotosocial.org)** is the server Stoots is built on. Stoots is a hard fork of it, also referred to as a "spite fork": it started from GoToSocial's code and is now developed separately, in its own direction.
- **[Phanpy](https://github.com/cheeaun/phanpy)** is the web app being bundled into Stoots, so you can read and post from your own server without installing anything else. It isn't in a release yet; until it is, use Phanpy or any other app separately.

**All original work belongs to the GoToSocial and Phanpy developers.** They wrote it, they keep the copyright in it, and their copyright notices and licences stay with their code. StuxieDev only claims the changes and additions made for Stoots.

Over time, Stoots will pivot away from both codebases and replace the inherited code with its own, area by area. The [roadmap](https://github.com/StuxieDev/Stoots/blob/main/ROADMAP.md) tracks that work.

Stoots isn't run or endorsed by either project, so please bring Stoots problems [to us](https://github.com/StuxieDev/Stoots/issues), not to them.

## Features

### Works with your favourite apps

Stoots implements the Mastodon client API, so most Mastodon apps work, including [Tusky](https://tusky.app/) on Android, [Feditext](https://github.com/feditext/feditext) on iOS and macOS, and [Phanpy](https://phanpy.social/) and [Elk](https://elk.zone/) in the browser.

### Choose who sees and replies to your posts

- Public, unlisted, followers-only and direct posts.
- [Interaction policies](https://docs.stoots.org/user_guide/settings/#default-interaction-policies) decide who can reply to, boost or quote your posts.
- Local-only posts stay on your server, even when boosted.

### Find people by any of their names

Stoots follows webfinger aliases, so a vanity handle like `@hello@example.dev` that points at another account still finds the right person. An alias is only accepted when the server vouches for the real account under its own name and the account agrees.

### Rich posts, RSS and themes

- Write posts in Markdown, with quotes, code blocks, lists and links.
- Opt in to an RSS feed of your public posts.
- Pick from a set of themes for your profile, or write your own CSS. Admins can add their own themes too.

### Easy to run

Stoots uses roughly 250–350 MiB of RAM and very little CPU, so it's happy on a small VPS, a single-board computer or an old laptop. The only thing it needs besides itself is a database, and SQLite works out of the box.

### Safety and security

- Strict post privacy and blocking.
- [HTTP signatures](https://datatracker.ietf.org/doc/html/draft-cavage-http-signatures-12) on everything sent and received.
- Built-in HTTPS with [Let's Encrypt](https://letsencrypt.org/).
- Two-factor sign-in with any authenticator app.
- Blocklist, allowlist and federation-mode controls, with [importable and subscribable](https://docs.stoots.org/admin/domain_permission_subscriptions/) domain lists.
- Sign in through your own [OpenID Connect](https://openid.net/connect/) provider if you like.

### Backend-first

Stoots doesn't include a web app for posting yet; [Phanpy is on its way](#where-stoots-comes-from). For now it serves profile and post pages, a settings panel and a [well-documented API](https://docs.stoots.org/api/swagger/), and you use whichever client you like.

## Moving to Stoots

- **From GoToSocial:** swap the container image for `ghcr.io/stuxiedev/stoots` and start it. Your settings, database and media carry straight over. See [Moving to Stoots](https://docs.stoots.org/getting_started/migrating/).
- **From Mastodon, Akkoma, Misskey and others:** move your account and followers with an account alias and a move, then import your follows, blocks and mutes. Importing a whole server is on the [roadmap](ROADMAP.md).

## Installing Stoots

See the [installation guide](https://docs.stoots.org/getting_started/installation/).

<!--releases-start-->
### Supported platforms

| OS      | Architecture          | Support    | Binary archive | Container |
| ------- | --------------------- | ---------- | -------------- | --------- |
| Linux   | x86-64/AMD64 (64-bit) | 🟢 Full    | Yes            | Yes       |
| Linux   | Armv8/ARM64 (64-bit)  | 🟢 Full    | Yes            | Yes       |
| FreeBSD | x86-64/AMD64 (64-bit) | 🟡 Partial | Yes            | No        |
| FreeBSD | Armv8/ARM64 (64-bit)  | 🟡 Partial | Yes            | No        |

x86-64 needs a CPU with the [x86-64-v2](https://en.wikipedia.org/wiki/X86-64-v2) instruction set (most made after about 2010). On FreeBSD, check [SQLite's notes](https://github.com/ncruces/go-sqlite3/wiki/Support-matrix), or use Postgres. 32-bit systems and OpenBSD aren't supported.

### Releases

Every release is on the [releases page](https://github.com/StuxieDev/Stoots/releases), as binary archives and as a container image:

```text
ghcr.io/stuxiedev/stoots:<version>
ghcr.io/stuxiedev/stoots:latest
```

### From source

Building from source is covered in [CONTRIBUTING.md](https://github.com/StuxieDev/Stoots/blob/main/CONTRIBUTING.md).
<!--releases-end-->

## Planning

- [Roadmap](ROADMAP.md): what's planned next.
- [Changelog](CHANGELOG.md): what's in each release.

## Contributing

Every bug report and feature request is welcome: open an [issue](https://github.com/StuxieDev/Stoots/issues). We work through security problems first, then bug reports by how serious they are, then feature requests. For questions, help setting up or just a chat, use [Discussions](https://github.com/StuxieDev/Stoots/discussions).

- **Talk to us before opening a pull request**, in an issue, so we can agree on the change first.
- **Using AI is fine** (including to find bugs and security problems), as long as you can read, understand and review your code and pull request yourself. People who use AI as an accessibility tool are very welcome; pull requests made with AI but without that understanding won't be accepted.
- **Security problems go privately to [hello@stuxie.dev](mailto:hello@stuxie.dev)** or [GitHub's private vulnerability reporting](https://github.com/StuxieDev/Stoots/security/advisories/new). Please don't open a pull request or discuss them publicly first. See [SECURITY.md](SECURITY.md).

The full guide is in [CONTRIBUTING.md](CONTRIBUTING.md), and everyone follows the [Code of Conduct](CODE_OF_CONDUCT.md).
<!--body-1-end-->

<!--body-2-start-->
## Versioning

Stoots is **pre-stable** and uses [Semantic Versioning](https://semver.org) on `0.x.y`. Its first stable release will switch to [Date Versioning](https://datevers.ing) (`YY.MM.DD`, the UTC release date) for good. The current version is in [VERSION.md](VERSION.md), and every release is in [CHANGELOG.md](CHANGELOG.md).

## Licence

Stoots is free software, licensed under the [GNU Affero General Public License v3.0 or later](LICENSE). If you run a modified copy for other people, the licence asks you to offer them its source. It's a modified version of GoToSocial, © the GoToSocial Authors, under the same licence. Each source file carries its own copyright notice; see [NOTICE.md](NOTICE.md).

The Stoots name, logo and default avatars are © 2026 StuxieDev and aren't covered by the AGPL. Please don't use them for other projects without permission.
<!--body-2-end-->
