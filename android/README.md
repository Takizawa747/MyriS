# MyriS Android app

The Android app is a single-activity Jetpack Compose app.

| | |
|---|---|
| Application ID | `com.myricbot.myris` (debug builds add `.debug`) |
| Minimum Android | 9 (API 28) |
| Target / compile SDK | 37 / 37.2 |
| Languages in this build | English (source), Azərbaycan dili, Türkçe, Русский |

## Build

You need JDK 17 or newer and the Android SDK (`ANDROID_HOME` or `local.properties`).
The Gradle wrapper downloads the right Gradle version.

```bash
cd android
./gradlew assembleDebug          # app/build/outputs/apk/debug/
./gradlew testDebugUnitTest      # JVM unit tests
./gradlew lintDebug              # Android lint, errors fail the build
./gradlew assembleRelease        # R8-shrunk release build
```

Instrumented tests need a device or emulator: `./gradlew connectedDebugAndroidTest`.

## Dependency verification

Gradle checks every dependency and plugin against the SHA-256 checksums in
`gradle/verification-metadata.xml`. If an artifact is missing from the file or its checksum
does not match, the build fails.

When a dependency or plugin changes, including in Dependabot pull requests, update the file by
running the tasks that CI runs with an empty Gradle user home, as on a fresh CI runner. With a
filled cache Gradle skips some POM and BOM files, and a clean build then fails on them. Check
that the new entries match what you changed, and commit the file with the change:

```bash
cd android
GRADLE_USER_HOME="$(mktemp -d)" ./gradlew --write-verification-metadata sha256 \
    assembleDebug assembleRelease lintDebug lintRelease \
    testDebugUnitTest assembleDebugAndroidTest cyclonedxDirectBom
```

This downloads Gradle and every dependency again, so it takes a few minutes; delete the
temporary directory afterwards. Gradle only adds entries to the file. To remove checksums of
versions that are no longer used, delete the file and run the command again.

The checksums are recorded on a Linux build host, as in CI. A few artifacts are platform-specific,
for example `aapt2` from the Android Gradle plugin, so a build on macOS or Windows can fail until
their checksums are added. Run the same command on that system to add them.

## Release signing

Release signing reads four environment variables and nothing else:

```
MYRIS_SIGNING_STORE_FILE
MYRIS_SIGNING_STORE_PASSWORD
MYRIS_SIGNING_KEY_ALIAS
MYRIS_SIGNING_KEY_PASSWORD
```

If any of them is missing, `assembleRelease` produces an unsigned APK. Keystores and
passwords must never be committed.

## Layout

```
app/src/main/kotlin/com/myricbot/myris/
  MainActivity.kt        the only activity
  navigation/            back stack of screens
  settings/              language and display settings
  ui/theme/              color tokens, contrast math, theme
  ui/components/         status badge, cards, rows, icons
  ui/screens/            Welcome, Settings, About
```

## Rules the build enforces

- No hard-coded user-visible text. Lint checks XML; `NoHardcodedUiTextTest` checks Compose code.
- Every language must have every string (`MissingTranslation` is an error).
- Text colors must pass WCAG AA contrast on every surface (`ContrastTest`).
- A status is always shown with color, icon and text together.
- Technical values (versions, hashes, terminal output) are always laid out left to right.
- No permission is added before the feature that needs it.
