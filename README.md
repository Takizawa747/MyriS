# MyriS — Myric Safe

**A free, privacy-first, modular security app for Android.**

> **Status:** 🟡 In development. There is no installable release yet.

## Planned features

- **Link Guard** — checks suspicious links and phishing pages on the device.
- **App Inspector / APK Guard** — APK signature, permission and risk analysis on the device.
- **DNS Guard** — blocks ads and trackers through a local DNS filter. Your traffic is not sent to any server.
- **Privacy Center, Identity Vault, App Lock, Call Guard.**
- **MyriS Terminal** — a built-in terminal with a Debian Linux environment.
- **MyriS Wiki** and an in-app assistant (`askai`) that answers questions about MyriS.
- **20+ languages**, including Azərbaycan dili and Türkçe.

## Principles

- **Free:** core features are not behind a paywall. No ads, no tracking.
- **Privacy-first:** everything that can run on the device runs on the device.
- **Honest security:** no "100% protection" claims. Every feature states what it does and what it does not do.
- **Signed updates:** every release and module is verified with a cryptographic signature.

## Requirements

- Android 9 or newer.

## Building

See [android/README.md](android/README.md).

## Backend

[`backend/`](backend/) holds `myris-api`, the MyriS server: a small Go service that keeps its
data in SQLite and ships as one static binary. It is a skeleton for now: the health check works,
and the device and administration APIs deny every request until authentication is in place.
It listens only on a unix socket or a loopback address and never logs IP addresses.
See [backend/README.md](backend/README.md).

## Website

[`web/`](web/) holds `myris-web`, a Cloudflare Worker that serves the public MyriS pages and
passes API requests to `myris-api` over a private connection, so the API has no public address
of its own. It forwards only the headers the API needs, never client addresses or cookies, and
stores no request logs. See [web/README.md](web/README.md).

## Security

Found a vulnerability? Please report it privately. See [SECURITY.md](SECURITY.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md).

## License

Not chosen yet. Until a license is added, this repository is not open source.
