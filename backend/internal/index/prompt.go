package index

import (
	"fmt"
	"sort"
	"strings"
)

// buildPrompt turns what the check found into a prompt an author can paste
// into a coding agent to adapt the project. It only states what the check
// confirmed (release files, executables of packages it opened, failing
// checks); anything else is left for the agent to ask about, never invented.
// It is empty when there is nothing to fix.
func buildPrompt(r *Report) string {
	var problems []Check
	for _, c := range r.Checks {
		if c.Status == CheckFail || c.Status == CheckWarn {
			problems = append(problems, c)
		}
	}
	if len(problems) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Get the GitHub repository %s ready to be listed and installed by OmaStore (the app store for Omarchy).\n", r.Repo)
	b.WriteString("Work in the local checkout of that repository. Read docs/authors.md of OmaStore or the omastore-manifest and omastore-release skills if you have them.\n\n")

	b.WriteString("## What OmaStore found\n\n")
	if r.Tag != "" {
		fmt.Fprintf(&b, "- Latest stable release: %s\n", r.Tag)
	} else {
		b.WriteString("- No stable release (pre-releases and drafts do not count).\n")
	}
	names := make([]string, 0, len(r.Assets))
	for _, a := range r.Assets {
		names = append(names, a.Name)
	}
	if len(names) > 0 {
		fmt.Fprintf(&b, "- Release files OmaStore can use: %s\n", strings.Join(names, ", "))
	}
	archs := make([]string, 0, len(r.Executables))
	for a := range r.Executables {
		archs = append(archs, a)
	}
	sort.Strings(archs)
	for _, a := range archs {
		fmt.Fprintf(&b, "- Executable found inside the %s package: %s\n", archLabel(a), r.Executables[a])
	}
	b.WriteString("\n## Problems to fix\n\n")
	for _, c := range problems {
		label := "warning"
		if c.Status == CheckFail {
			label = "FAILS"
		}
		fmt.Fprintf(&b, "- [%s] %s: %s", label, c.Item, c.Detail)
		if c.Fix != "" {
			fmt.Fprintf(&b, " Suggested fix: %s.", strings.TrimSuffix(c.Fix, "."))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n## What to do\n\n")
	b.WriteString("1. `omastore.toml` at the repository root is what lists the app. Its fields are optional; declaring `asset` (release file, `{version}` is the tag without the leading v) and `exec` (executable inside the package) under `[linux.x86_64]` / `[linux.aarch64]` avoids guessing. `strict = true` is my choice, not yours: do not add it unless I ask.\n")
	if r.SuggestedManifest != "" {
		b.WriteString("   Starting point built from the release (uncomment and complete `exec` only with a path you confirmed in the real package):\n\n```toml\n")
		b.WriteString(strings.TrimRight(r.SuggestedManifest, "\n"))
		b.WriteString("\n```\n")
	}
	// Only ask for release work when the check found something wrong with it:
	// a project that already releases and attests well is left alone.
	step := 2
	if r.Tag == "" || len(r.Assets) == 0 || hasProblem(problems, "Checksum", "Package on", "Architecture") {
		fmt.Fprintf(&b, "%d. The release workflow (GitHub Actions, triggered by a version tag) must publish `<app>-<version>-x86_64-linux.tar.gz` and `<app>-<version>-aarch64-linux.tar.gz` to a stable release, with GitHub's sha256 digest or a `checksums.txt`.\n", step)
		step++
	}
	if r.Tag == "" || hasProblem(problems, "Build provenance") {
		fmt.Fprintf(&b, "%d. Add build provenance to the release workflow with `actions/attest-build-provenance` (`permissions: id-token: write, attestations: write, contents: read`) for the release files (optional unless the manifest is strict; users can require it).\n", step)
	}
	b.WriteString("\n## Rules\n\n")
	b.WriteString("- Do not invent executable paths, file names or build steps. If you cannot confirm one from the repository or from a built package, ask me.\n")
	b.WriteString("- Do not tag, publish a release or push without my confirmation.\n")
	fmt.Fprintf(&b, "- When done, validate with `omastore lint-manifest` and, after a release exists, `omastore check %s`; both must show no failures.\n", r.Repo)
	return b.String()
}

// hasProblem reports whether some problem's item starts with one of prefixes.
func hasProblem(problems []Check, prefixes ...string) bool {
	for _, c := range problems {
		for _, p := range prefixes {
			if strings.HasPrefix(c.Item, p) {
				return true
			}
		}
	}
	return false
}
