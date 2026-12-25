<p align="center"><img src="web/assets/logo.png" width="72" alt="Stoots"></p>

# Contributing to Stoots <!-- omit in toc -->

Thanks for helping make Stoots better! Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Security problems come first

**Found a security problem? Don't open a pull request or an issue, and don't discuss it in public.** Report it privately first: email [hello@stuxie.dev](mailto:hello@stuxie.dev), or use [GitHub's private vulnerability reporting](https://github.com/StuxieDev/Stoots/security/advisories/new). Security problems are our highest priority. [SECURITY.md](SECURITY.md) has the details.

## Bug reports and feature requests

**Every bug report and feature request is welcome.** Open a [GitHub issue](https://github.com/StuxieDev/Stoots/issues). For bugs, say which version you're running (shown in your server's footer and at `/api/v1/instance`), what you did, what you expected and what happened instead.

Have a question, need help setting up, or want to talk an idea through before it's ready to be an issue? Start a thread in [GitHub Discussions](https://github.com/StuxieDev/Stoots/discussions). Bugs and feature requests still go in issues, so we can track them.

We work through them in this order:

1. **Security problems**, always first.
2. **Bug reports**, by how serious each one is: something that loses data or breaks federation comes before a small glitch.
3. **Feature requests.**

## Using AI

You're welcome to use AI to help you, including to find bugs and security problems. But **you must be able to read, understand and review your own code and pull request, as a person**, and answer questions about it.

We know some people use AI as an accessibility tool, and you're very welcome here. What we won't accept is pull requests from people using AI without understanding what it produced.

## Pull requests

- **Talk to us before you open a pull request.** Open an issue (or comment on an existing one) first, so we can agree on the change together before you put time into it. Pull requests without one may be closed.
- Branch off `test` and open your pull request into `test`.
- Keep each pull request to one change, with tests for new behaviour and `gofmt`-formatted code.
- New source files carry the Stoots header (`Stoots` / `Copyright (C) StuxieDev hello@stuxie.dev` / the AGPL text). Files that already have a copyright header keep it.
- Add a line to the next release's section of [CHANGELOG.md](CHANGELOG.md) if your change is something people will notice.

## Branches and going live

- **`main` is what's live.** Nothing is pushed to it directly: it only changes when a pull request from `staging` is merged, and each merge publishes that release's container image, binaries and GitHub release.
- **`staging` is the last check before live.** It only changes when a pull request from `test` is merged, and each merge publishes `ghcr.io/stuxiedev/stoots:staging`.
- **Work happens on `test`**, or on a feature branch off `test` that's merged back into it. Releases are made on `test` too; `commit.sh` / `commit.bat` refuse to run on `staging` or `main`.
- **Going live:** push `test` with its tag (`git push origin test --tags`), open a pull request into staging (`gh pr create --base staging --head test`), check staging once it's merged, then open one from staging into main (`gh pr create --base main --head staging`). Pull requests are merged only with the owner's go-ahead.

## Releasing

Stoots is pre-stable, on SemVer `0.x.y`. Declaring the first stable release is the owner's call; when it happens, that release and every one after it uses Date Versioning (`YY.MM.DD`, `-1`, `-2`… for later releases the same UTC day). There's no `1.0.0`.

1. Add the release to [CHANGELOG.md](CHANGELOG.md), with sections in the order Added, Changed, Fixed, Removed, Security, Deprecated.
2. Put the new version in [VERSION.md](VERSION.md).
3. Update the README if anything there changed.
4. Run `./commit.sh` (or `commit.bat`) on `test`. It commits, and tags the release `v<version>`.
5. Follow the going-live steps above.

## Development

### Building Stoots

#### Binary

You need Go installed: the version is at the top of `go.mod` (see [Go's install guide](https://go.dev/doc/install)). Stoots builds on Linux, macOS and FreeBSD; on Windows, use WSL.

```bash
git clone https://github.com/StuxieDev/Stoots.git
cd Stoots
VERSION=dev ./scripts/build.sh
```

This builds the `stoots` binary. Go modules come from the `vendor` folder, so the build doesn't download anything.

For automatic re-compiling during development, you can use [nodemon](https://www.npmjs.com/package/nodemon):

```bash
nodemon -e go --signal SIGTERM --exec "go run ./cmd/stoots --host localhost testrig start || exit 1"
```

#### Container image

The `Dockerfile` builds everything itself (web assets, API reference, licences and binary), so you only need Docker with [buildx](https://docs.docker.com/build/concepts/overview/#buildx):

```bash
docker buildx build --build-arg VERSION=dev -t stoots:dev .
```

For another architecture, add `--platform linux/arm64` (or both, `--platform linux/amd64,linux/arm64`, with `--push`).

### Stylesheet / Web dev

Stoots uses Gin templates in the `web/template` folder. Static assets are stored in `web/assets`. Source files for stylesheets and JS bundles (for frontend enhancement, and the settings interface) are stored in `web/source`, and bundled from there to the `web/assets/dist` folder (gitignored).

To bundle changes, you need [Node.js](https://nodejs.org/en/download/) and [Yarn](https://classic.yarnpkg.com/en/docs/install).

Using [NVM](https://github.com/nvm-sh/nvm) is one convenient way to install them which also supports managing different Node versions.

To install frontend dependencies:

```bash
yarn --cwd ./web/source install && yarn --cwd ./web/source ts-patch install
```

The `ts-patch` step is necessary because of Typia, which we use for some type validation: see [Typia install docs](https://typia.io/docs/setup/#manual-setup).

To recompile frontend bundles into `web/assets/dist`:

```bash
yarn --cwd ./web/source build
```

#### Checking in Safari's engine (WebKit) on Windows

GNOME Web is a Safari-like browser on the same WebKit engine, and it runs in WSL's Ubuntu. To check the web pages or the settings panel in it, run Stoots (for example the [standalone testrig](#standalone-testrig-with-pinafore)) inside Ubuntu (`wsl -d Ubuntu`), then open it there:

```bash
epiphany http://localhost:8080/
```

The window opens on the Windows desktop. It draws without the GPU, so it's slower than a real browser. It's a good first check for CSS, layout and the settings panel's JavaScript, but still try a real iPhone or Mac before relying on it.

#### Live Reloading

For a more convenient development environment, you can run a livereloading version of the bundler alongside the [testrig](#testing).

First build the Stoots binary with DEBUG=1 to enable the testrig:

``` bash
DEBUG=1 ./scripts/build.sh
```

Now open two terminals.

In the first terminal, run the testrig on port 8081, using the binary you just built:

```bash
DEBUG=1 STOOTS_PORT=8081 ./stoots testrig start
```

Then start the bundler, which will run on port 8080, and proxy requests to the testrig instance where needed.

``` bash
NODE_ENV=development yarn --cwd ./web/source dev
```

You can then log in to the Stoots settings panel at `http://localhost:8080/settings` and see your changes reflected in real time as the dev bundler reloads.

The livereloading bundler *will not* change the bundled assets in `dist/`, so once you are finished with changes and want to deploy it somewhere, you have to run `node web/source` to generate production-ready bundles.

### Project Structure

For project structure, Stoots follows a standard and widely accepted project layout [defined here](https://github.com/golang-standards/project-layout). As the author writes:

> This is a basic layout for Go application projects. It's not an official standard defined by the core Go dev team; however, it is a set of common historical and emerging project layout patterns in the Go ecosystem.

Where possible, we prefer more files and packages of shorter length that very clearly pertain to definable chunks of application logic, rather than fewer but longer files: if one `.go` file is pushing 1,000 lines of code, it's probably too long.

#### Finding your way around the code

Most of the crucial business logic of the application is found inside the various packages and subpackages of the `internal` directory. Here's a brief summary of each of these:

`internal/ap` - ActivityPub utility functions and interfaces.

`internal/api` - Models, routers, and utilities for the client and federated (ActivityPub) APIs. This is where routes are attached to the router, and where you want to be if you're adding a route.

`internal/concurrency` - Worker models used by the processor and other queues.

`internal/config` - Code for configuration flags, CLI flag parsing, and getting/setting config.

`internal/db` - DB interfaces for interacting with sqlite/postgres databases. Database migration code is in `internal/db/bundb/migrations`.

`internal/email` - Email functionality, email sending via SMTP.

`internal/federation` - ActivityPub federation code; implements `go-fed` interfaces.

`internal/federation/federatingdb` - Implementation of `go-fed`'s Database interface.

`internal/federation/dereferencing` - Code for making http calls to fetch resources from remote instances.

`internal/stoots` - Stoots server startup/shutdown logic.

`internal/gtserror` - Error models.

`internal/gtsmodel` - Database and internal models. This is where `bundb` annotations live.

`internal/httpclient` - The HTTP client used by Stoots for making requests to remote resources.

`internal/id` - Code for generating IDs (ULIDs) for database models.

`internal/log` - Our logging implementation.

`internal/media` - Code related to managing + processing media attachments; images, video, emojis, etc.

`internal/messages` - Models for wrapping worker messages.

`internal/middleware` - Gin Gonic router middlewares: http signature checking, cache control, token checks, etc.

`internal/netutil` - HTTP / net request validation code.

`internal/oauth` - Wrapper code/interfaces for OAuth server implementation.

`internal/oidc` - Wrapper code/interfaces for OIDC claims and callbacks.

`internal/processing` - Logic for processing messages produced by the federation or client APIs. Much of the core business logic of Stoots is contained here.

`internal/regexes` - Regular expressions used for text parsing and matching of URLs, hashtags, mentions, etc.

`internal/router` - Wrapper for Gin HTTP router. Core HTTP logic is contained here. The router exposes functions for attaching routes, which are used by the code in `internal/api` handlers.

`internal/storage` - Wrapper for `codeberg.org/gruf/go-store` implementations. Local file storage and s3 logic goes here.

`internal/stream` - Websockets streaming logic.

`internal/text` - Text parsing and transformation. Status parsing logic is contained here -- both plain and markdown.

`internal/timeline` - Status timeline management code.

`internal/trans` - Code for exporting models to json backup files from the database, and importing backup json files into the database.

`internal/transport` - HTTP transport code and utilities.

`internal/typeutils` - Code for converting from internal database models to json, and back, or from ActivityPub format to internal database model format and vice versa. Basically, serdes.

`internal/uris` - Utilities for generating URIs used throughout Stoots.

`internal/util` - Odds and ends; small utility functions used by more than one package.

`internal/validate` - Model validation code -- currently not really used.

`internal/visibility` - Status visibility checking and filtering.

`internal/web` - Web UI handlers, specifically for serving web pages, the landing page, settings panels.

### Style / Linting / Formatting

It is a good idea to read the short official [Effective Go](https://golang.org/doc/effective_go) page before submitting code: this document is the foundation of many a style guide, for good reason, and Stoots more or less follows its advice.

Another useful style guide that we try to follow: [this one](https://github.com/bahlo/go-styleguide).

In addition, here are some specific highlights from Uber's Go style guide which agree with what we try to do in Stoots:

- [Group Similar Declarations](https://github.com/uber-go/guide/blob/master/style.md#group-similar-declarations).
- [Reduce Nesting](https://github.com/uber-go/guide/blob/master/style.md#reduce-nesting).
- [Unnecessary Else](https://github.com/uber-go/guide/blob/master/style.md#unnecessary-else).
- [Local Variable Declarations](https://github.com/uber-go/guide/blob/master/style.md#local-variable-declarations).
- [Reduce Scope of Variables](https://github.com/uber-go/guide/blob/master/style.md#reduce-scope-of-variables).
- [Initializing Structs](https://github.com/uber-go/guide/blob/master/style.md#initializing-structs).

Before you submit any code, make sure to run `go fmt ./...` to update whitespace and other opinionated formatting.

We use [golangci-lint](https://golangci-lint.run/) for linting, which allows us to catch style inconsistencies and potential bugs or security issues, using static code analysis.

If you make a PR that doesn't pass the linter, it will be rejected. As such, it's good practice to run the linter locally before pushing or opening a PR.

To do this, first install the linter following the instructions [here](https://golangci-lint.run/welcome/install/).

Then, you can run the linter with:

```bash
golangci-lint run
```

If there's no output, great! It passed :)

### Testing

Stoots provides a [testrig](https://github.com/StuxieDev/Stoots/tree/main/testrig) with a number of mock packages you can use in integration tests.

One thing that *isn't* mocked is the Database interface because it's just easier to use an in-memory SQLite database than to mock everything out.

#### Standalone Testrig with Pinafore

You can launch a testrig as a standalone server running at localhost, which you can connect to using something like [Pinafore](https://github.com/nolanlawson/pinafore/).

To do this, first build the stoots binary with `DEBUG=1 ./scripts/build.sh`.

Then, launch the testrig with the `DEBUG` environment variable set by invoking the binary as follows:

```bash
DEBUG=1 ./stoots testrig start
```

To run Pinafore locally in dev mode, first clone the [Pinafore](https://github.com/nolanlawson/pinafore/) repository, and then run the following commands in the cloned directory:

```bash
yarn # install dependencies
yarn run dev
```

The Pinafore instance will start running on `localhost:4002`.

To connect to the testrig, navigate to `http://localhost:4002` and enter your instance name as `localhost:8080`.

At the login screen, enter the email address `zork@example.org` and password `password`. You will get a confirmation prompt. Accept, and you are logged in as Zork.

Note the following constraints:

- Since the testrig uses an in-memory database by default, the database will be destroyed when the testrig is stopped.
- If you stop the testrig and start it again, by default any tokens or applications you created during your tests will also be removed. As such, you need to log out and in again every time you stop/start the rig.
- The testrig does not make any actual external HTTP calls, so federation will not work from a testrig.

##### Configuring the Standalone Testrig

By default the standalone testrig uses an in-memory SQLite database, which is filled with test data when starting up, and is cleared when shutting down, but you can tweak this (and a few other settings) with environment variables:

- `STOOTS_LOG_LEVEL` - you can set this to `trace` if you want to see all DB queries.
- `STOOTS_TESTRIG_SKIP_DB_SETUP` - set this to any value to skip the creation of tables and population of test data when the testrig starts.
- `STOOTS_TESTRIG_SKIP_DB_TEARDOWN` - set this to any value to skip the deletion of tables and test data when the testrig stops.
- `STOOTS_STORAGE_BACKEND` - this uses in-memory storage by default, but you can set this to `s3` to use a locally-running Minio etc for testing.
- `STOOTS_DB_TYPE` - you can change this to `postgres` to test against a locally-running Postgres intance.
- `STOOTS_DB_ADDRESS` - this is set to `:memory:` by default. You can change this to use an sqlite.db file somewhere, or set it to a Postgres address.
- `STOOTS_DB_PORT`, `STOOTS_DB_USER`, `STOOTS_DB_PASSWORD`, `STOOTS_DB_DATABASE`, `STOOTS_DB_TLS_MODE`, `STOOTS_DB_TLS_CA_CERT` - you can set these if you change `STOOTS_DB_ADDRESS` to `postgres` and don't use `STOOTS_DB_POSTGRES_CONNECTION_STRING`.
- `STOOTS_DB_POSTGRES_CONNECTION_STRING` - use this to provide a Postgres connection string if you don't want to set all the db env variables mentioned in the previous point.

Using these variables you can also (albeit awkwardly) test migrations from one schema to another.

For example, to test SQLite migrations:

1. Switch to main branch.
2. Build the debug binary, and then start the testrig with `DEBUG=1 STOOTS_LOG_LEVEL=trace STOOTS_DB_ADDRESS=./sqlite.test.db STOOTS_TESTRIG_SKIP_DB_TEARDOWN=1 ./stoots testrig start`. This instructs the testrig to use trace logging, use an actual file for the SQLite db, and to skip tearing it down when finished.
3. Stop the testrig.
4. The file `sqlite.test.db` now contains the schema and test models from the main branch.
5. Switch to the branch with the migration you want to test.
6. Build the debug binary, and then start the testrig with `DEBUG=1 STOOTS_LOG_LEVEL=trace STOOTS_DB_ADDRESS=./sqlite.test.db STOOTS_TESTRIG_SKIP_DB_SETUP=1 ./stoots testrig start`. This instructs the testrig to use trace logging, and to use the already-populated sqlite.test.db file.
7. You should see logging for migrations.

#### Running automated tests

Tests can be run against both SQLite and Postgres.

##### SQLite

If you would like to run tests as quickly as possible, using an SQLite in-memory database, use:

```bash
go test ./...
```

##### Postgres

If you want to run tests against a Postgres database on localhost, run:

```bash
STOOTS_DB_TYPE="postgres" STOOTS_DB_ADDRESS="localhost" go test -p 1 ./...
```

In the above command, it is assumed you are using the default Postgres password of `postgres`.

We set `-p 1` when running against Postgres because it requires tests to run in serial, not in parallel.

#### CLI Tests

In [./test/envparsing.sh](./test/envparsing.sh) there's a test for making sure that CLI flags, config, and environment variables get parsed as expected.

Although this test *is* part of the CI/CD testing process, you probably won't need to worry too much about running it yourself. That is, unless you're messing about with code inside the `main` package in `cmd/stoots`, or inside the `config` package in `internal/config`.

#### Federation

By using the support for loading TLS files from disk it is possible to have two or more local instances with TLS to allow for (manually) testing federation.

You'll need to set the following configuration options:

- `STOOTS_TLS_CERTIFICATE_CHAIN`: poiting to a PEM-encoded certificate chain including the public certificate.
- `STOOTS_TLS_CERTIFICATE_KEY`: pointing to a PEM-encoded private key.

Additionally, for the Go HTTP client to recognise certificates issued by a custom CA as valid, you'll need to set one of:

- `SSL_CERT_FILE`: pointing to the public key of your custom CA.
- `SSL_CERT_DIR`: a `:`-separated list of directories to load CA certificates from.

The above `SSL_CERT` variables work on Unix-like systems only, excluding Mac. See https://pkg.go.dev/crypto/x509#SystemCertPool. If you are running your tests on an architecture that doesn't support setting the above variables, you can instead disable TLS certificate verification for the HTTP client entirely by setting `http-client.tls-insecure-skip-verify` to `true` in the config.yaml file.

You'll additionally need functioning DNS for your two instance names, which you can achieve through entries in `/etc/hosts` or by running a local DNS server like [dnsmasq](https://thekelleys.org.uk/dnsmasq/doc.html).

### Updating Swagger docs

Stoots uses [go-swagger](https://goswagger.io) to generate Swagger API documentation from code annotations.

If you change Swagger annotations on any of the API paths, you can generate a new Swagger file at `./docs/api/swagger.yaml`, and copy that file to web assets, by running:

```bash
go run ./vendor/github.com/go-swagger/go-swagger/cmd/swagger \
generate spec --scan-models --exclude-deps -o docs/api/swagger.yaml \
&& cp docs/api/swagger.yaml web/assets/swagger.yaml
```

You shouldn't need to install go-swagger to run this command, as it's already included in the `vendor` folder.

### CI/CD configuration

The workflows are in `.github/workflows`: `ci.yml` runs the tests and the web bundle on every push to `test` and every pull request, `release.yml` publishes from `staging` and `main`, and `docs.yml` publishes the docs site.

`ci.yml` splits the Go tests across 8 shards that run side by side, and a newer push cancels the run it replaces. `.github/ci/test-shard.sh` picks each shard's packages, balancing them by how long their tests took (`.github/ci/test-timings.txt`). A new package is tested straight away and counts as 30 seconds until the timings are refreshed. If one shard gets much slower than the rest, refresh the timings from a recent run with `.github/ci/timings.sh <run id>`.

`release.yml` doesn't rerun the tests when CI has already passed for exactly the same files. Merging `test` → `staging` → `main` makes new commits but keeps the same files, so the tests the pull request ran still count.

## Other Useful Stuff

Various bits and bobs.

### Running migrations on a Postgres DB backup locally

It may be useful when testing or debugging migrations to be able to run them against a copy of a real instance's Postgres database locally.

Basic steps for this:

First dump the Postgres database on the remote machine, and copy the dump over to your development machine.

Now create a local Postgres container and mount the dump into it with, for example:

```bash
docker run -it --name postgres --network host -e POSTGRES_PASSWORD=postgres -v /path/to/db_dump:/db_dump postgres
```

In a separate terminal window, execute a command inside the running container to load the dump into the "postgres" database:

```bash
docker exec -it --user postgres postgres psql -X -f /db_dump postgres
```

With the Postgres container still running, run Stoots and point it towards the container. Use the appropriate `STOOTS_HOST` (and `STOOTS_ACCOUNT_DOMAIN`) values for the instance you dumped:
  
  ```bash
  STOOTS_HOST=example.org \
  STOOTS_DB_TYPE=postgres \
  STOOTS_DB_POSTGRES_CONNECTION_STRING=postgres://postgres:postgres@localhost:5432/postgres \
  ./stoots migrations run
  ```

When you're done messing around, don't forget to remove any containers that you started up, and remove any lingering volumes with `docker volume prune`, else you might end up filling your disk with unused temporary volumes.
