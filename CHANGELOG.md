# Changelog

All notable changes to OmaStore are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.0] - 2026-12-19

### Changed

- Building now requires Go 1.27.3 or later (previously Go 1.27.0).
- Updated Go dependencies, including go-git, SQLite, compression, Sigstore and YAML.

### Fixed

- Fixed invalid YAML frontmatter in the `omastore-check` and `omastore-release`
  skills so agents can parse their descriptions. Added a regression test for all
  bundled skill frontmatter.
- Updated the build toolchain to Go 1.27.5 and `golang.org/x/net` to 0.65.0 to
  address vulnerabilities reported by `govulncheck`.

## [0.9.0] - 2026-12-05

### Changed

- One rule (`install.Admit`) decides what is installable for indexing,
  snapshot import, `omastore check` and install/update; install evaluates it
  again on current data. `index.Version` is now 17, so stored repositories are
  reprocessed.
- Install and update verify the build attestation again before downloading
  when provenance is required (the index-time result is no longer trusted).
- CI and `make check` now run staticcheck, and CI also runs govulncheck
  (`make staticcheck`, `make vulncheck`). Tar extraction no longer lists the
  deprecated `TypeRegA`, which Go's reader already maps to `TypeReg`.
- Go dependencies updated, including sigstore-go 1.4.1, klauspost/compress
  1.20.5 and golang.org/x/image 0.48.0.

### Added

- **Strict mode** for authors: `strict = true` in `omastore.toml` requires a
  declared `asset` and `exec` (no fallback) and a verified build attestation.
  Off by default; apps without it work as before.
- `omastore check` builds a prompt for a coding agent that adapts the
  repository, from the facts it confirmed: `omastore check --prompt`, the
  `prompt` field of `author.check` (protocol 7) and a copy button on the
  Publish page.

## [0.8.1] - 2026-12-01

### Fixed

- The interface no longer crashes on Qt 6.12.0 when its window is resized, for
  example by tiling another window next to it (#25). This works around a bug in
  Qt itself (QTBUG-151670), fixed in Qt 6.12.1.

## [0.8.0] - 2026-11-28

### Added

- Linux aarch64 releases (for example Omarchy on Apple Silicon), accepted by
  the installers and the `omastore-bin` PKGBUILD (#18).
- Installations made by `install.sh` set up a user timer that refreshes the
  catalog and runs the automatic updates at midnight and noon.

### Changed

- The packaged `omastore-index.timer` runs at midnight and noon instead of once
  a day.

### Fixed

- The published catalog snapshot is refreshed again: the daily workflow only
  restored the previous snapshot, so new apps and releases never appeared in it.
- An imported catalog snapshot no longer offers x86_64-only apps as installable
  on other machines.

### Security

- Release builds use Go 1.27.4 and updated modules, replacing Go 1.26.1 and
  dependencies with known vulnerabilities. Building from source needs Go 1.27
  (or Go's automatic toolchain download).

## [0.7.1] - 2026-11-02

### Fixed

- Opening an app whose README is long and contains a table no longer crashes
  the interface on Qt 6.12 (#15). Long Markdown is shown in sections, one text
  item each, keeping tables, code blocks and reference-style links intact.

## [0.7.0] - 2026-10-24

### Added

- Settings can install or update the bundled author skills for coding agents,
  preserving existing copies in backups and reporting installation failures.

### Fixed

- `make install` installs missing author skills and refreshes changed copies for
  installed coding agents, backing up unmanaged copies.

## [0.6.0] - 2026-10-24

### Added

- A “See what’s new” action alongside OmaStore updates opens the full release
  notes with Markdown formatting and scrolling, including before restarting.

### Fixed

- Installed apps remain visible, searchable and removable when their release is
  unavailable or their repository leaves the catalog.
- Partial catalog refreshes report failures while retaining successful changes;
  incomplete automatic checks remain due for the next startup.
- Automatic updates run at most two apps at a time and stop starting queued apps
  when automatic updates are disabled.
- OmaStore's update dialog shows the notes returned with the installed release,
  even when release metadata changes after the initial update check.

## [0.5.3] - 2026-10-23

### Fixed

- Apps with the same display name now share one catalog entry, preferring
  the repository with more stars and then the oldest repository when tied.
  Search results and category counts follow the same selection; installed
  apps remain accessible even when another repository wins the catalog slot.

## [0.5.2] - 2026-10-11

### Fixed

- Apps declaring `Audio` or `Video` now appear in the same **Audio/Video**
  catalog category as apps declaring `AudioVideo`. Existing catalog entries
  are grouped on database upgrade; installed desktop entries retain the
  categories declared by each app.

## [0.5.1] - 2026-10-10

### Fixed

- The released `omastore-gui` no longer requires a newer Qt than the systems
  it runs on have: the release and frontend CI builds run in a pinned Arch
  snapshot (Qt 6.10) instead of the rolling `archlinux:latest`, and
  `make check-qt-floor` fails the build if the GUI needs Qt symbols above the
  floor.

## [0.5.0] - 2026-10-10

### Added

- The Publish your app checker downloads the release files selected for both
  architectures and inspects their checksums, package contents, executables,
  architecture and declared user service executables without installing or
  running them. It also checks whether catalog images can be displayed and
  reports release notes, README links and system dependency availability.

### Changed

- Tag builds create a draft release. Publication waits for the tag's CI and
  release build to pass on the same commit.

## [0.4.1] - 2026-10-07

### Added

- Report and block problem apps: **Report this app to OmaStore** opens an issue
  form, and apps listed in `catalog/blocklist.txt` (read at every refresh)
  leave the catalog, are never installed or updated, and show the reason to
  people who have them installed (`omastore show` too).
- Catalog snapshot: a daily workflow publishes `catalog.json` with a build
  attestation, and a first run with an empty catalog imports it instead of
  discovering everything from GitHub, so the catalog appears at once even
  without a token. It is used only when the attestation comes from OmaStore's
  catalog workflow, and entries whose downloads point outside the app's own
  releases are dropped. `omastore export-catalog` writes it.

### Fixed

- Installing an app's system dependencies works with the socket-activated
  daemon: `omastored.service` no longer sets `NoNewPrivileges`, which made the
  setuid `pkexec` refuse to run.
- Per-architecture checksum files (`SHA256SUMS-x86_64`) are read as checksums,
  not listed as binaries for that architecture.
- The Installed page header keeps the search field on screen next to the
  automatic-updates switch, and the gallery buttons are no longer cut off.
- English counts read “1 app” and “5 apps” instead of “app(s)”.
- New screenshots of the catalog and an app page.

## [0.4.0] - 2026-10-06

### Added

- Apps can declare user services in `omastore.toml` (`[services.<id>]`,
  `type = "systemd-user"`). OmaStore generates the unit for the installed
  version, enables and starts it when asked, restarts it on update only if it
  was running, follows rollbacks and removes only what it created on
  uninstall. The app page lists the managed services.
- Keyboard: `h/j/k/l` move through the catalog, `i` installs and `u` updates
  the open app (saying why when they cannot), and `?` or F1 lists every
  shortcut.
- `omastore://owner/repo` links open the app's page. A second launch (a link,
  the menu) goes to the window already open instead of opening another one.
- The interface is translated into Brazilian Portuguese, including category
  names, and follows the system language. Building the translations needs
  `qt6-tools`; `make translations` refreshes `frontend/i18n/*.ts`.
- Automatic updates, on by default: installed apps whose new release can be
  verified update on their own after `omarchy update`, when the store opens
  (refreshing the installed apps at most every 12 hours) and from the daily
  timer, with a notification of what changed. Updates without a checksum and
  broken installs wait for you. A switch on the Installed page and
  `omastore auto-update on|off` turn it off; `omastore update --auto` is the
  command the hook and the timer run. Self-update upgrades the Omarchy hook
  install.sh wrote. Protocol 3 adds `settings.get`/`settings.set`.
- Build provenance: when indexing, OmaStore verifies with Sigstore the GitHub
  artifact attestation of the file each architecture would install, and
  accepts only one signed by a workflow of the app's own repository. The app
  page shows "Built by this repository's GitHub Actions" (workflow and tag)
  or that there is no provenance, and `omastore show` and `omastore check`
  report it. A new Settings dialog (and `omastore require-provenance on`)
  can allow only files with provenance; automatic updates follow it.

### Changed

- Installing or self-updating OmaStore always installs the current author
  skills: a copy of the same skill that OmaStore did not install (an older
  version, or one copied by hand) is moved to
  `~/.local/share/omastore/skill-backups/` instead of blocking the update.
- The author skills cover `[services]`, build provenance, automatic updates
  and `omastore://` links.
- The catalog loads 60 apps at a time and the next ones as you scroll, so a
  large catalog opens quickly; the count shows “60+ apps” until the end.
- The README was rewritten around installing and using the store.

## [0.3.5] - 2026-10-05

### Added

- App pages render the app's `CHANGELOG.md` with the theme's Markdown styles.

## [0.3.4] - 2026-10-05

### Added

- Each installed app shows its install, update and rollback history.

## [0.3.3] - 2026-10-05

### Changed

- GitHub discovery finds more repositories and falls back to other credentials
  when one is rejected.

## [0.3.2] - 2026-10-04

### Fixed

- A repository found through a direct seed, manifest search or GraphQL snapshot
  is rechecked after its `omastore.toml` is merged, even if an earlier check
  marked it as not an app.
- The app reports the release tag as its version, and category and topic labels
  are shown consistently across the interface.

## [0.3.1] - 2026-10-04

### Changed

- The audio and video category is displayed as “Audio/Video” in the interface.
- An asset declared in `omastore.toml` that the release does not have makes
  the app not installable on that architecture, instead of falling back to the
  automatic choice. A release that ships something else beside the app (a
  plugin backend, say) no longer gets that file installed as the app.

## [0.3.0] - 2026-10-02

### Added

- Updates can be undone: an update keeps the version it replaced on disk, and
  "Go back" on the app's page (`omastore rollback`) returns to it without
  downloading anything.
- Missing libraries: after installing, OmaStore reads the app's executable
  (never runs it) and lists the shared libraries the system lacks, or a
  binary built for another architecture, with the package that provides them
  when pacman's file database is available (`pacman -F`).
- "Repair" for an installed app whose executable disappeared.
- The screenshot gallery is a slideshow: it advances every 5 seconds and
  pauses while the pointer or the keyboard focus is on it, with the Pause
  button, and from the start with reduced motion.
- A banner when the interface talks to an older daemon that lacks some of
  its features.

### Changed

- Every action shows its state: the star takes the accent fill when starred
  and says why it cannot be used, removing an app shows progress, canceling
  and going back ask first, the jobs bar names each stage and notices can be
  closed. Finished jobs are no longer announced again when the window opens.
- New look built on the system UI font and Omarchy's fonts, with a consistent
  type scale, spacing and buttons; disabled buttons keep a readable label.
- A file with neither a GitHub digest nor a published checksum is installed
  only after you confirm it, for the file actually downloaded, the same way in
  the interface, the CLI (`--allow-unverified`) and updates.
- Installing OmaStore over an older installation (`make install`,
  `install.sh`) takes over from it: the catalog and the apps are kept and the
  OmaStore that was running is closed. `scripts/install.sh` reinstalls over a
  per-user installation without `--force`.

### Fixed

- A release whose files were replaced under the same tag is indexed again:
  before, every install of it failed the checksum. A release indexed while it
  was still being uploaded is completed on the next refresh.
- Removing an app that is running is refused instead of pulling its files out
  from under it ("Remove anyway" forces it).
- An outdated pacman database is reported with the fix (`omarchy update`)
  instead of a generic download error.
- The gallery controls no longer widen the app's page in a narrow window or
  with a large font.

## [0.2.0] - 2026-09-30

### Added

- OmaStore updates itself: an installation made by `install.sh` sees new
  releases in the sidebar ("Update OmaStore", then "Restart OmaStore") and with
  `omastore self-update [--check]`; `omastore update --check --notify` (and the
  Omarchy hook) reports it too. The release tarball must match its published
  SHA-256, the switch is all or nothing, and the previous version stays until
  the next update. Package installations keep updating through pacman.
- Demo GIF in the README.
- The skills for app authors are installed for every coding agent Omarchy
  offers, in the same directories Omarchy uses for its own skills:
  `~/.agents/skills` (OpenCode, Copilot, Gemini, Cursor, Crush, Oh My Pi,
  Grok, Muse, OpenClaw…), Claude Code, Codex, Pi and Hermes with its
  profiles — only for the agents installed. Self-update keeps them current,
  `--uninstall` removes them and `--no-skills` is remembered.
- Accessibility: every text color meets WCAG AAA (7:1) on any Omarchy theme,
  light or dark. The theme's own colors are adjusted when needed, keeping
  their hue; borders and the focus ring get at least 3:1. Without Omarchy the
  palette follows the system's light/dark preference. Links and the similar
  apps are reachable from the keyboard with a visible focus ring, cards and
  screenshots have names for screen readers, and error messages stay until
  dismissed.
- Animations: pages fade and slide in, catalog cards fade in and glide to
  their new place when filtering, hover colors ease and notices rise into
  view. They turn instant with reduced motion (`gtk-enable-animations=false`
  in the GTK settings, or `OMASTORE_REDUCE_MOTION=1`).
- Star button on an app's page: liking an app stars its repository on GitHub
  (and removes the star when pressed again). Needs `gh auth login` or
  `GITHUB_TOKEN`; CLI: `omastore star`/`omastore unstar`.
- System dependencies: the `depends` and `optdepends` of the app's `PKGBUILD`
  or `.SRCINFO` are shown on its page, and after installing the app OmaStore
  offers to install the missing ones with pacman (`pkexec`, asks for the
  administrator password). Packages only in the AUR are listed but never
  installed. CLI: `omastore deps [--install]`.
- Release notes: an app's page shows what changed in its latest release
  ("What's new in v1.3"), and `omastore show` and `omastore update --check`
  print them.
- "Report a problem" on an app's page, and after a failed install or update:
  opens a new issue on the app's repository prefilled with the versions, the
  architecture, the release files and the error. Nothing is sent until you
  submit it on GitHub.
- "Open" button for installed apps (through their menu entry, `gtk-launch`).
- Omarchy integration: `install.sh` adds a `post-update` hook, so
  `omarchy-update` also tells you about updates to your OmaStore apps
  (`--no-hooks` skips it; packages ship it in `/usr/share/omastore/omarchy/`).
  Clicking the update notification opens the app, or the Installed page when
  there are several (`omastore-gui --page installed`). Terminal apps open
  through `omarchy-launch-or-focus-tui`: Omarchy's terminal, and an already
  open window is focused instead of starting a second one.

### Fixed

- `omastore.toml` categories follow the freedesktop registry: `2DGraphics` and
  `3DGraphics` are accepted, as are `X-` extensions, and names the
  specification does not register (which `desktop-file-validate` rejects) are
  reported instead of going into the menu entry.

- Publish page: an empty `omastore.toml` can be tested (the checkbox, not the
  text, decides whether the local file is sent), and a pass with a local file
  says "works with this omastore.toml; push it" instead of "ready".
- The checker no longer promises the app "shows up for everyone on the next
  refresh": it warns when the `omarchy` topic is missing (anonymous clients
  only find repositories by topic), mentions the up-to-7-day wait for
  repositories seen before they had a manifest, points to
  `omastore index owner/repo`, and says that it does not download or run the app.
- `omastore-check` audit script: a GitHub access failure (bad token, rate
  limit, network) is no longer reported as a missing `omastore.toml`; it no
  longer needs `gh` to read the manifest.
- `omastore-release` templates use the same action versions as OmaStore's own
  release and attest the tarballs' build provenance.

- Indexing without a GitHub token now makes progress across runs: repositories
  without an app `omastore.toml` are remembered for 7 days instead of being
  checked again on every run, and a new repository costs one request instead
  of two.
- Repository names are case-insensitive, as on GitHub: `omastore show PCH/Rawmakase`
  finds `pch/rawmakase` (also `install`, `uninstall`, `update` and the RPC methods).
- The CLI and the daemon can no longer change the same app at the same time;
  the second one fails with a "busy" error instead of racing.
- A client that stops reading the daemon's socket is disconnected instead of
  slowing down indexing and the other clients.
- An index run that changed nothing no longer tells the interface to reload.

### Changed

- Repository names are validated by a single rule everywhere (owner with
  letters, digits and hyphens; repository starting with a letter or digit).

## [0.1.0] - 2026-09-30

First public release.

### Added

- Catalog of standalone Omarchy apps from GitHub repositories that publish an
  `omastore.toml`, found through code search, the `omarchy` topic and curated
  lists, with descriptions, icons, screenshots, categories and search
  (BM25, typo tolerance, Portuguese queries).
- One-click installation of the latest release into your account: checksum
  verification when published, protected extraction, launcher in
  `~/.local/bin`, menu entry and icon; updates, update notifications and clean
  uninstallation, without `sudo`.
- Qt Quick interface that follows the active Omarchy theme, with the catalog
  streaming in while it is indexed.
- **Publish your app** page and `omastore check` for authors, plus Claude Code
  skills to write the manifest, set up releases and audit an app.
- `install.sh`, `omastore-bin` PKGBUILD, reproducible release tarball with
  build provenance attestation, and optional systemd socket and daily timer.

[Unreleased]: https://github.com/KitsuneForgering/OmaStore/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.9.0...v1.0.0
[0.9.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/KitsuneForgering/OmaStore/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/KitsuneForgering/OmaStore/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.5.3...v0.6.0
[0.5.3]: https://github.com/KitsuneForgering/OmaStore/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/KitsuneForgering/OmaStore/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/KitsuneForgering/OmaStore/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/KitsuneForgering/OmaStore/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.5...v0.4.0
[0.3.5]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/KitsuneForgering/OmaStore/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/KitsuneForgering/OmaStore/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/KitsuneForgering/OmaStore/releases/tag/v0.1.0
