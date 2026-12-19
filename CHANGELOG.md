# Changelog

All notable changes to this project are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions
follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Android app skeleton: single activity, Jetpack Compose, Welcome, Settings and About screens.
- In-app language choice: English, Azərbaycan dili, Türkçe, Русский, or the system language.
- Reduce motion setting that also follows the system animation setting.
- Design tokens with a WCAG contrast test, status badges with color, icon and text.
- Hardening: no permissions, backups and device transfer disabled, HTTPS only, R8 in release.
- CI: build, lint, unit tests, SBOM, secret scanning and dependency updates.
- Android dependency verification: Gradle checks SHA-256 checksums of all dependencies and plugins.
- Backend skeleton (`backend/`): Go service `myris-api` with a health check, deny-by-default device
  and administration APIs, JSON errors with request IDs, an access log without IP addresses, and
  SQLite (WAL) with embedded migrations. Listens only on a unix socket or loopback.
- Backend CI: gofmt, vet, race-enabled tests, govulncheck, static linux/arm64 and linux/amd64
  builds, and Dependabot updates for Go modules.
- Website (`web/`): Cloudflare Worker `myris-web` with a placeholder home page, a 404 page and
  strict security headers. API requests under `/myris/api` go to `myris-api` through a Workers
  VPC service binding, with only the needed headers, a 64 KiB body limit and a 30 s timeout.
  No `workers.dev` address and no stored invocation logs. Route and service ID stay out of the
  repository and are added at deploy time.
- Website CI: type-check, tests, dry-run builds, and Dependabot updates for npm.
