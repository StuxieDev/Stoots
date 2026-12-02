# Single sign-on (OIDC)

Stoots can let people sign in with an account they already have somewhere else, instead of a Stoots password. It uses [OpenID Connect](https://openid.net/connect/) (OIDC), the standard behind “Sign in with…” buttons, so it works with any OIDC provider: self-hosted ones like [Authentik](https://goauthentik.io/), [Keycloak](https://www.keycloak.org/) and [Dex](https://dexidp.io/), or hosted ones like GitLab and Google.

This guide walks through setting it up. Every setting is described in full on the [OIDC settings page](../configuration/oidc.md).

!!! note "How it changes sign-in"
    With OIDC on, the settings panel and every Mastodon-compatible app send people to your provider to sign in. Stoots passwords stop being used for signing in. People who already have a Stoots account can keep it: see [Existing accounts](#existing-accounts).

## How it works

1. Someone opens the Stoots settings panel or signs in from an app.
2. Stoots sends them to your provider's sign-in page.
3. They sign in there (with a password, a passkey, two-factor, whatever your provider asks for).
4. The provider sends them back to Stoots at `https://<your host>/auth/callback`, with a few facts about them (“claims”): a stable ID, their email address, the username they'd like, and the groups they're in.
5. The first time, Stoots asks them to pick a username, filled in from the provider's suggestion. Usernames can't change later, because the fediverse finds accounts by them.

Stoots remembers each person by the provider's stable ID (the `sub` claim), not their email or username, so you can rename people in the provider without them losing their Stoots account.

## What you need

- Stoots running, reachable at its `host` over HTTPS.
- An OIDC provider that people can reach in their browser, and that Stoots can reach over the network.
- Your provider must send an **email address** for each person. New accounts can't be made without one, and each address can only be used by one Stoots account.

## The general steps

Whatever your provider, setting up OIDC is the same three steps.

**1. Register Stoots with your provider.** Create an “application” or “client” for Stoots, with:

| Setting | Value |
|---|---|
| Client type | Confidential (it has a client secret) |
| Redirect URI / callback URL | `https://<your host>/auth/callback`, for example `https://social.example.org/auth/callback` |
| Scopes | `openid`, `email`, `profile`, and `groups` if your provider offers it |

The provider gives you a **client ID** and a **client secret**, and has an **issuer** address. That's the address whose `/.well-known/openid-configuration` your provider publishes.

**2. Tell Stoots about the provider.** In `config.yaml`:

```yaml
oidc-enabled: true
oidc-idp-name: "Authentik"          # the name people see when signing in
oidc-issuer: "https://auth.example.org/application/o/stoots/"
oidc-client-id: "the client ID"
oidc-client-secret: "the client secret"
oidc-scopes: ["openid", "email", "profile", "groups"]
```

Or the same with environment variables: `STOOTS_OIDC_ENABLED=true`, `STOOTS_OIDC_ISSUER=…`, `STOOTS_OIDC_CLIENT_ID=…` and so on.

!!! warning "Keep the secret secret"
    The client secret is a password for Stoots itself. Keep it out of anything public, such as a `docker-compose.yaml` in a public repository; an environment file that only the server can read is a good place for it.

**3. Restart Stoots,** then open `https://<your host>/settings`. You should be sent to your provider to sign in.

## Authentik

These steps are for Authentik 2024 or later; older versions name things slightly differently.

1. In the Authentik admin interface, go to **Applications → Applications** and choose **Create with provider** (or **Create with wizard**).
2. Name the application **Stoots** and give it a slug, for example `stoots`.
3. Choose **OAuth2/OpenID Provider** as the provider type.
4. Set:
    - **Client type:** Confidential
    - **Redirect URIs/Origins:** `https://<your host>/auth/callback` (mode: strict)
    - **Signing key:** any key, such as the default self-signed certificate
    - **Scopes:** keep the defaults (`openid`, `email`, `profile`)
5. Finish, then open the new provider and copy the **Client ID**, **Client Secret** and **OpenID Configuration Issuer**. The issuer looks like `https://auth.example.org/application/o/stoots/`, including the trailing slash.

Then in Stoots:

```yaml
oidc-enabled: true
oidc-idp-name: "Authentik"
oidc-issuer: "https://auth.example.org/application/o/stoots/"
oidc-client-id: "the client ID"
oidc-client-secret: "the client secret"
```

Authentik puts each person's groups in the `groups` claim of its `profile` scope, so [group rules](#admins-and-allowed-groups) work without anything extra.

To control who can sign in at all, use Authentik's own **policy bindings** on the Stoots application, or Stoots' `oidc-allowed-groups`.

## Keycloak

These steps are for Keycloak 20 or later (the “new” admin console).

1. Pick the realm your users are in, or create one (**Create realm**).
2. Go to **Clients → Create client**:
    - **Client type:** OpenID Connect
    - **Client ID:** `stoots`
3. On the next page, turn on **Client authentication**, and keep **Standard flow** on.
4. On the next page, set **Valid redirect URIs** to `https://<your host>/auth/callback`, and **Web origins** to `https://<your host>`. Save.
5. Open the client's **Credentials** tab and copy the **Client secret**.

Keycloak doesn't send groups unless you ask it to. To use [group rules](#admins-and-allowed-groups):

1. Go to **Client scopes → Create client scope**, name it `groups`, type **Default**, and save.
2. In the new scope's **Mappers** tab, choose **Configure a new mapper → Group Membership**:
    - **Name:** groups
    - **Token Claim Name:** `groups`
    - **Full group path:** off (so groups arrive as `admins`, not `/admins`)
    - **Add to ID token** and **Add to userinfo:** on
3. Back in **Clients → stoots → Client scopes**, choose **Add client scope**, pick `groups` and add it as **Default**.

Your issuer is the realm's address: `https://keycloak.example.org/realms/<realm>`.

```yaml
oidc-enabled: true
oidc-idp-name: "Keycloak"
oidc-issuer: "https://keycloak.example.org/realms/myrealm"
oidc-client-id: "stoots"
oidc-client-secret: "the client secret"
```

## Admins and allowed groups

If your provider sends groups (see above), Stoots can use them:

```yaml
# Only people in one of these groups can sign in. Empty means everyone can.
oidc-allowed-groups: ["stoots-users"]

# People in one of these groups are Stoots admins.
oidc-admin-groups: ["stoots-admins"]
```

Group names must match exactly what your provider sends. Someone in an admin group is made an admin when their account is created or when they sign in.

## Existing accounts

If people already have Stoots accounts with passwords, they can keep them. Turn on `oidc-link-existing` for a short while:

```yaml
oidc-link-existing: true
```

When someone signs in through the provider for the first time, Stoots looks for an existing account with the **same email address** and links it. Ask everyone to sign in once, then turn `oidc-link-existing` off again: while it's on, anyone who controls an email address in your provider could take over the Stoots account with that address.

## Troubleshooting

**“invalid redirect URI” on the provider's page.** The callback must match exactly, including `https://` and the host Stoots runs on: `https://<your host>/auth/callback`. Check the `host` setting if Stoots sits behind a proxy.

**Signing in fails with an error about a scope.** Your provider doesn't know one of the scopes Stoots asks for, usually `groups`. Either create it (see the Keycloak steps), or ask for fewer: `oidc-scopes: ["openid", "email", "profile"]`.

**“email” missing, or a new account can't be created.** The provider isn't sending an email address. Make sure the `email` scope is allowed for the Stoots client and that the person has an email address set.

**Stoots can't reach the issuer.** Stoots fetches `<issuer>/.well-known/openid-configuration` when it starts. Open that address from the Stoots server (for example with `curl`) to check it answers, and that the issuer in your settings matches the `issuer` value it returns, including any trailing slash.

**Admin rights don't apply.** Check the groups your provider actually sends. In Keycloak, make sure the `groups` mapper is on the client and **Full group path** is off; in Authentik, check the person really is in the group.

!!! tip "Testing first"
    Try OIDC on a test copy of your server, or with a test account, before switching everyone over. If something goes wrong, set `oidc-enabled: false` and restart to go back to Stoots passwords.
