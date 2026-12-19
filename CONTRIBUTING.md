# Contributing to MyriS

Thank you for your interest. This repository is written in English: code, comments,
commit messages, issues and documents.

## Current state

MyriS is in early development and **no license has been chosen yet**. Until there is a
license, we cannot accept code contributions from outside the project. These are welcome
right now:

- bug reports and feature ideas (use the issue forms);
- reviews of translations by native speakers;
- privacy and security feedback (vulnerabilities go through [SECURITY.md](SECURITY.md), never a public issue).

## Workflow

- `main` is protected. Work happens on short-lived branches such as `feature/language-picker`
  or `fix/backup-rules`, and lands through a pull request.
- Keep pull requests small and focused on one change.
- Commit messages: imperative mood and a short summary line, for example
  `Add contrast test for status colors`. Explain *why* in the body when it is not obvious.
- CI must be green before merge.

## Building and testing

See [android/README.md](android/README.md). Before you open a pull request:

```bash
cd android
./gradlew testDebugUnitTest lintDebug assembleRelease
```

For the backend, see [backend/README.md](backend/README.md):

```bash
cd backend
gofmt -l .
go vet ./...
go test -race -count=1 ./...
```

## Rules for code

- **No secrets in the repository.** Keys, keystores, tokens and passwords come from the
  environment only. CI scans every push for secrets.
- **No hard-coded user-visible text.** Add strings to `values/strings.xml` first.
- **New permissions need a reason.** Explain in the pull request why the feature needs it
  and what happens if the user denies it.
- **New dependencies need a reason.** Say why it is needed, its license, and that it is maintained.
  Fewer dependencies mean a smaller attack surface. When you add or update an Android
  dependency, also update `android/gradle/verification-metadata.xml` as described in
  [android/README.md](android/README.md#dependency-verification).
- **Accessibility:** status is never shown by color alone, touch targets are at least 48dp,
  and text colors must pass the contrast test.
- **Honest UI:** no fake progress, fake scans or "100% protection" claims.

## Translations

English is the source language. A new string is added to `values/strings.xml` first,
then to every `values-xx/strings.xml`. Machine translation is only a draft: a native
speaker must review it before release. Names (MyriS, Myric Safe) are not translated.
