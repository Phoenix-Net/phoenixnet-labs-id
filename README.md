# <div align="center"><img  src=".github/assets/phoenixnet_logo_small.png" width="100"/> </br>PhoenixNet-Labs ID</div>

PhoenixNet-Labs ID is a fork of Pocket ID; an easy-to-use OpenID Connect Certified™ and OAuth 2.0 provider that lets users sign in to your applications with passkeys.

PhoenixNet-Labs ID improves on Pocket ID in a few simple ways:

- **Okta-like navigation**, including an overhauled administration experience
- **Okta-like login experience**
- **Categories** for sorting your applications into folders, each with its own name and icon
- **Login previews** with a built-in previewer, for both mobile and desktop
- And even more is planned down the road!

### Okta-like navigation and administration

<img src=".github/assets/okta_nav.png" alt="My apps with categories in the Okta-like layout" width="1200">

<img src=".github/assets/okta_admin.png" alt="The administration overview in the Okta-like layout" width="1200">

### Okta-like login

<img src=".github/assets/okta_login.jpg" alt="The Okta-like sign-in page" width="1200">

_PhoenixNet-Labs ID is not affiliated with or endorsed by Okta._

The original goal of Pocket ID was to be a simple and easy-to-use. There are other self-hosted OIDC and OAuth 2.0 providers like [Keycloak](https://www.keycloak.org/) or [ORY Hydra](https://www.ory.sh/hydra/) but they are often too complex for simple use cases.

Additionally, what makes Pocket ID special is that it only supports [passkey](https://www.passkeys.io/) authentication, which means you don’t need a password. Some people might not like this idea at first, but I believe passkeys are the future, and once you try them, you’ll love them. For example, you can now use a physical Yubikey to sign in to all your self-hosted services easily and securely.

<a href="https://openid.net/certification/certified-openid-providers-profiles">
    <img src="https://github.com/user-attachments/assets/697a8b8f-61bc-412f-8222-5410da7292c7" height="80" alt="OpenID Connect Certified">
</a>

## Setup

Pocket ID can be set up in multiple ways. The easiest and recommended way is to use Docker.

Visit the [documentation](https://pocket-id.org/docs) for the setup guide and more information.

### Staying up to date with Pocket ID

Changes from Pocket ID's `main` branch are still merged into this fork. When they conflict with the features above, the conflicts are resolved here. Please don’t report problems with those features to Pocket ID, since they only exist in this fork.

## Contribute

You're very welcome to contribute to Pocket ID! Please follow the [contribution guide](https://github.com/pocket-id/.github/blob/main/CONTRIBUTING.md) to get started. See the [development guide](https://pocket-id.org/docs/helping-out/development) for setup, formatting, and testing instructions.
