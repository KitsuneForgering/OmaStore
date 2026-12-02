# TODO — OmaStore

Open work, in the order in which the pieces depend on each other. Each item must end with
`make test` passing. Finished items are removed: the history of phases 0–18 is in git
(this file before 2026-10-01).

## Phase 15 — Admission by manifest and provenance

- [ ] Require provenance by default (today: warned about in `omastore check` and in the authors guide, required only with the *Install only apps with build provenance* setting). Decision: warn first, make it blocking in a later version.
- [ ] Generate, from the repository, release and file data, a diagnosis and a copyable prompt to adapt the project: manifest, build/release workflow, attestation and validation commands. Do not invent executable paths or build steps that cannot be confirmed.

## Catalog growth

The catalog starts nearly empty until authors adopt `omastore.toml`, so first runs and authors come first.

- [ ] Add a `CATALOG_TOKEN` secret (a personal token) so the `Catalog snapshot` workflow can use code search
- [ ] Open PRs with the suggested manifest in the apps that were installable before the manifest became mandatory; target: 5 apps from 3 authors (2026-09-30: ZacharyZhang-NY/OmaPhoto#12, pch/rawmakase#27, michaelmonetized/omadesign#188)

## Checks on a real Omarchy session

- [ ] `pkexec` from the socket-activated (systemd `--user`) daemon: polkit must find the graphical agent for a process outside the login session (on Omarchy that agent is the shell's own, `/usr/share/omarchy/shell/plugins/polkit`)
- [ ] The notification click opens the GUI, and a TUI app opens and is focused on a second launch

## Smaller features

- [ ] Graphical-session user services: let `[services]` order a unit after `graphical-session.target` (`PartOf`/`WantedBy`) and set `RestartSec`/`RestartPreventExitStatus`, so units like Omakade's `omakade-guide-button` can be managed (btsouth/omakade#86)

- [ ] Read `.PKGINFO` `depend` lines from `.pkg.tar.zst` assets when the repository has no PKGBUILD

## Distribution

- [ ] Publish on the AUR (see `docs/ideas/distribution.md`)

## Future ideas

Detailed proposals, with evidence and cost, live in [`docs/ideas/`](docs/ideas/README.md)
(signatures and the sandbox are in `trust.md`). Not written up yet:

