# Moving to Stoots

## From GoToSocial

Stoots reads GoToSocial's settings, database and media as they are, so a GoToSocial server can switch over in place.

!!! warning
    Treat the move as one way. Stoots releases change the database as they add features, and going back to GoToSocial afterwards isn't supported. Back up your database and media first (see [Backup and restore](../admin/backup_and_restore.md)).

### What carries over unchanged

- **Settings:** your `config.yaml` and every `GTS_` environment variable work as they are. Stoots's own prefix is `STOOTS_` (`GTS_HOST` becomes `STOOTS_HOST`); when both are set, `STOOTS_` wins. Stoots logs the `GTS_` variables it finds when it starts.
- **Database:** SQLite or Postgres. The default Postgres database name is still `gotosocial`, so you don't need to set it.
- **Media and certificates:** if you keep GoToSocial's default folders (`/gotosocial/storage` and `/gotosocial/storage/certs`), Stoots finds them and uses them. It logs `using GoToSocial's old default location` when it does.
- **Accounts, posts, follows and sign-ins:** all kept. People will need to sign in to the settings panel again once, because its cookie has a new name.

### Before you switch, if you use Postgres

- Stoots' search needs the `pg_trgm` extension. It comes with the official Postgres image and most installs, and Stoots enables it itself on Postgres 13 and later. On older Postgres, or if you've installed Postgres without its contrib modules, see [The pg_trgm extension](../configuration/database.md#the-pg_trgm-extension).
- The first start builds new search indexes, which can take a while on a big server. Leave it running until it's done rather than restarting it.

### With Docker

1. Stop your server and back up its storage folder.
2. In your `docker-compose.yaml`, change the image:

    ```yaml
    image: ghcr.io/stuxiedev/stoots:latest
    ```

    You can leave the volume mounted at `/gotosocial/storage` and the `GTS_` settings as they are.

3. Start it again: `docker compose up -d`.

When you're ready, tidy up (you don't have to, but it's where Stoots is heading):

- Mount your data at `/stoots/storage` instead of `/gotosocial/storage`. If you use SQLite, point the database setting at the new place too (`STOOTS_DB_ADDRESS: /stoots/storage/sqlite.db`), and change any other setting that names `/gotosocial/...`, such as `storage-local-base-path` or `letsencrypt-cert-dir`.
- Rename your `GTS_` variables to `STOOTS_`.

### Without Docker

1. Stop GoToSocial and back up your database and storage folder.
2. Download the Stoots release archive for your system from the [releases page](https://github.com/StuxieDev/Stoots/releases).
3. Replace the `gotosocial` binary and the `web` folder with the ones from the archive, keeping your `config.yaml`.
4. Update your service to run `stoots --config-path ./config.yaml server start` (the example [systemd service](https://github.com/StuxieDev/Stoots/blob/main/example/stoots.service) shows how).
5. Start it again.

### What other servers notice

Other servers see your server's software as `stoots` in its NodeInfo, and Stoots' own user agent on its requests. Nothing else changes for them: your accounts, posts and follows keep the same addresses.

## From Mastodon, Akkoma, Misskey and other servers

You can move your account from any server that supports account moves:

1. Create your account on your Stoots server.
2. On Stoots, add your old account as an alias, then start the move from your old server. Your followers move across automatically. See [Migration](../user_guide/migration.md#move-an-account-to-your-stoots-account-move-to-stoots).
3. Export your follows, blocks and mutes from your old server as CSV files, and import them in the Stoots settings panel. See [Export & Import](../user_guide/settings.md#export-import).
4. Optionally, bring your old posts across: see [Importing posts](../user_guide/importing_posts.md).

Moving a whole server from Mastodon, Akkoma or Misskey in one go is on the [roadmap](https://github.com/StuxieDev/Stoots/blob/main/ROADMAP.md).
