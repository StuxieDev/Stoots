# Bare metal

This guide walks you through getting Stoots up and running on bare metal using the official binary releases.

## Prepare VPS

In a terminal on the VPS or your homeserver, make the directory that Stoots will run from, the directory it will use as storage, and the directory it will store LetsEncrypt certificates in.

This means we need the following hierarchy:

```
.
└── stoots
    └── storage
        └── certs
```

You can create that in one go with:

```bash
mkdir -p /stoots/storage/certs
```

If you don't have root permissions on the machine, use something like `~/stoots` instead.

## Download Release

In a terminal on the VPS or your homeserver, change into the base directory for Stoots you just created above:

```bash
cd /stoots
```

Now, download the latest Stoots release archive corresponding to the operating system and architecture you're running on.

!!! tip
    You can find the list of releases [right here](https://github.com/StuxieDev/Stoots/releases), arranged with the newest release at the top.

For example, to download a version for running on 64-bit Linux:

```bash
STOOTS_VERSION=X.Y.Z # replace this
STOOTS_TARGET=linux_amd64
wget https://github.com/StuxieDev/Stoots/releases/download/v${STOOTS_VERSION}/stoots_${STOOTS_VERSION}_${STOOTS_TARGET}.tar.gz
```

Then extract it:

```bash
tar -xzf stoots_${STOOTS_VERSION}_${STOOTS_TARGET}.tar.gz
```

This will put the `stoots` binary in your current directory, in addition to the `web` folder, which contains assets for the web frontend, and an `example` folder, which contains a sample configuration file.


## Edit Configuration File

Create a new configuration file, based on the `config.yaml` from the `example` folder. You can copy the whole file, but make sure you only retain settings you've changed. This makes it easier to review configuration changes on release upgrades.

You'll probably need to change the following settings:

- Set `host` to whatever hostname you're going to be running the server on (eg., `example.org`).
- Set `port` to `443`.
- Set `storage-local-base-path` to the storage directory you created above (eg., `/stoots/storage`).
- Set `letsencrypt-enabled` to `true`.
- Set `letsencrypt-cert-dir` to the certificate storage directory you created above (eg., `/stoots/storage/certs`).

The above options assume you're using SQLite as your database. If you want to use Postgres instead, see [here](../../configuration/database.md) for the config options.

!!! info "Optional configuration"
    
    There are many other configuration options documented in the config.yaml file, which you can use to further customize the behavior of your Stoots instance. These use sensible defaults where possible, so you don't necessarily need to make any changes to them right now, but here are a few you may be interested in:
    
    - `instance-languages`: array of [BCP47 language tags](https://en.wikipedia.org/wiki/IETF_language_tag) which determines the preferred languages of your instance.
    - `media-remote-cache-days`: number of days to keep remote media cached in storage.
    - `smtp-*`: settings to allow your Stoots instance to connect to an email server and send notification emails.

    If you decide to set/change any of these variables later on, be sure to restart your Stoots instance after making the changes.

## Run the Binary

You can now run the binary.

Start the Stoots server with the following command:

```bash
./stoots --config-path ./config.yaml server start
```

The server should now start up and you should be able to access the splash page by navigating to your domain in the browser. Note that it might take up to a minute or so for your LetsEncrypt certificates to be created for the first time, so refresh a few times if necessary.

Note that for this example we're assuming that we're allowed to run on port 443 (standard https port), and that nothing else is running on this port.

## Create your user

You can use the Stoots binary to also create and promote your user account. This is all documented in our [Creating users](../user_creation.md) guide.

## Login

You should now be able to log in to your instance using the email address and password of the account you just created.

## (Optional) Enable the systemd service

If you don't like manually starting Stoots on every boot you might want to create a systemd service that does that for you.

First stop your Stoots instance.

Then create a new user and group for your Stoots installation:

```bash
sudo useradd -r stoots
sudo groupadd stoots
sudo usermod -a -G stoots stoots
```

Then make them the owner of your Stoots installation since they will need to read and write in it:

```bash
sudo chown -R stoots:stoots /stoots
```

You can find a `stoots.service` file in the `example` folder on [our repository](https://github.com/StuxieDev/Stoots/raw/main/example/stoots.service) or your installation.

Copy it to `/etc/systemd/system/stoots.service`:

```bash
sudo cp /stoots/example/stoots.service /etc/systemd/system/
```

Then use `sudoedit /etc/systemd/system/stoots.service` to open the file in an editor. If you installed Stoots in a directory different from the `/stoots` path used in this guide, change the `ExecStart=` and `WorkingDirectory=` lines according to your installation.

!!! info "Running on ports 80 and 443"
    
    If you've been following this guide word for word, your Stoots instance will be configured to bind to ports 443 and 80, which are known as privileged ports. To allow the Stoots user to bind to these, you need to uncomment the line about `CAP_NET_BIND_SERVICE` in the service file by removing the leading `#`.
    
    Before:
    
    ```
    #AmbientCapabilities=CAP_NET_BIND_SERVICE
    ```
    
    After:
    
    ```
    AmbientCapabilities=CAP_NET_BIND_SERVICE
    ```
    
    If you later decide to run Stoots using a reverse proxy (see below) you may want to re-comment this line to remove the privileges, since the reverse proxy will bind to the privileged ports instead.

After you're done editing, save and close the file, and run the following command to enable the service:

```bash
sudo systemctl enable --now stoots.service
```

Stoots should now be up and running.

## (Optional) Reverse proxy

If you want to run other webservers on port 443 or want to add an additional layer of security you might want to use a [reverse proxy](../reverse_proxy/index.md). We have guides available for a couple of popular open source options and will gladly take pull requests to add more.
