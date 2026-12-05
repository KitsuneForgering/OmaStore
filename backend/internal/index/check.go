package index

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/KitsuneForgering/OmaStore/backend/internal/asset"
	"github.com/KitsuneForgering/OmaStore/backend/internal/github"
	"github.com/KitsuneForgering/OmaStore/backend/internal/install"
	"github.com/KitsuneForgering/OmaStore/backend/internal/manifest"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
	"github.com/KitsuneForgering/OmaStore/backend/internal/sysdeps"
)

// Check statuses: a failure keeps the app out of the catalog or from
// installing; a warning only makes the experience worse.
const (
	CheckOK   = "ok"
	CheckWarn = "warning"
	CheckFail = "fail"
)

// Check is one item of a compatibility report.
type Check struct {
	Status string
	Item   string
	Detail string
	Fix    string
}

// Report is what the store understands of a repository, for its author.
type Report struct {
	Repo        string
	Name        string
	Summary     string
	Category    string
	IconURL     string
	Screenshots []string
	Tag         string
	Assets      []store.Asset
	Checks      []Check
	// SuggestedManifest is a starter omastore.toml built from the release,
	// when the repository has no manifest or declares no asset.
	SuggestedManifest string
	// LocalManifest means the report used a manifest given by the author
	// instead of the published one: compatible then means "compatible once
	// this file is pushed", not "ready".
	LocalManifest bool
	// Executables are the executables found inside the packages the check
	// opened, by architecture.
	Executables map[string]string
	// Prompt is a ready-to-paste prompt for a coding agent that adapts the
	// repository; empty when there is nothing to fix.
	Prompt string
}

// Compatible reports whether nothing failed.
func (r *Report) Compatible() bool {
	for _, c := range r.Checks {
		if c.Status == CheckFail {
			return false
		}
	}
	return true
}

func (r *Report) add(status, item, detail, fix string) {
	r.Checks = append(r.Checks, Check{Status: status, Item: item, Detail: detail, Fix: fix})
}

// Check diagnoses whether a repository can enter the catalog and be installed
// on this machine, running the same rules as indexing without writing to the
// database. override, when not nil, is used as the omastore.toml instead of
// the published one (to test a manifest before pushing it).
func (ix *Indexer) Check(ctx context.Context, name string, override *string) (*Report, error) {
	r := &Report{Repo: name, LocalManifest: override != nil}
	repo, _, _, err := ix.GH.GetRepo(ctx, name, "")
	if github.IsNotFound(err) {
		r.add(CheckFail, "Repository", "not found, or private", "make the repository public on GitHub")
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	if repo.FullName != "" {
		name, r.Repo = repo.FullName, repo.FullName
	}
	if repo.Archived {
		r.add(CheckFail, "Repository", "archived: archived repositories are left out", "unarchive it on GitHub")
		return r, nil
	}

	// Manifest: a missing one fails, but the rest of the report still shows
	// what the store would infer, with a suggested file to start from.
	var data string
	found := true
	if override != nil {
		data = *override
	} else if data, found, err = ix.GH.File(ctx, name, manifest.FileName, repo.DefaultBranch, manifest.MaxSize); err != nil {
		var rl *github.RateLimitError
		if errors.As(err, &rl) {
			return nil, err
		}
		r.add(CheckFail, manifest.FileName, "unreadable: "+err.Error(), "")
		found = false
	}
	m := &manifest.Manifest{Kind: manifest.KindApp}
	switch {
	case !found:
		r.add(CheckFail, manifest.FileName, "missing at the root of the default branch: the store ignores the repository",
			"add omastore.toml (it may be empty; the suggestion below is a start) and push it")
	default:
		parsed, problems, err := manifest.Parse([]byte(data), true)
		if err != nil {
			r.add(CheckFail, manifest.FileName, err.Error(), "fix the TOML syntax; `omastore lint-manifest` shows the line")
			return r, nil
		}
		for _, p := range problems {
			status := CheckWarn
			if !p.Warning && strings.HasPrefix(p.Field, "services.") {
				status = CheckFail
			}
			r.add(status, manifest.FileName, p.String(), "fix the service declaration; see the authors guide")
		}
		if parsed == nil { // unknown fields: read it the lenient way, like the indexer
			var lenientProblems []manifest.Problem
			parsed, lenientProblems, _ = manifest.Parse([]byte(data), false)
			for _, p := range lenientProblems {
				if !p.Warning && strings.HasPrefix(p.Field, "services.") {
					r.add(CheckFail, manifest.FileName, p.String(), "fix the service declaration; see the authors guide")
				}
			}
		}
		m = parsed
		if !m.IsApp() {
			r.add(CheckFail, "Kind", "kind = "+m.Kind+": OmaStore only lists standalone apps",
				`remove kind or set kind = "app"`)
			return r, nil
		}
		where := "published"
		if override != nil {
			where = "local, not published yet"
		}
		r.add(CheckOK, manifest.FileName, where, "")
	}

	// Code search for omastore.toml needs a GitHub token; the topic search
	// also works anonymously, so without the topic many users never find it.
	if contains(repo.Topics, "omarchy") {
		r.add(CheckOK, "Discovery", "omarchy topic: found with or without a GitHub token", "")
	} else {
		r.add(CheckWarn, "Discovery", "no omarchy topic: only found by manifest search, which needs a GitHub token",
			"add the omarchy topic to the repository (Settings → Topics)")
	}

	sha, err := ix.GH.HeadSHA(ctx, name, repo.DefaultBranch, "")
	if err != nil {
		return nil, err
	}
	rel, err := ix.GH.LatestRelease(ctx, name)
	if err != nil {
		return nil, err
	}
	app, assets, err := ix.extract(ctx, repo, sha, rel, m)
	if err != nil {
		return nil, err
	}
	r.Name, r.Summary, r.Category = app.Name, app.Summary, app.Category
	r.IconURL, r.Screenshots, r.Tag, r.Assets = app.IconURL, app.Screenshots, tagOf(rel), assets
	if rel != nil {
		if strings.TrimSpace(app.Readme) == "" {
			r.add(CheckWarn, "README", "no app description page found", "add a README that explains what the app does")
		} else if !strings.Contains(strings.ToLower(app.Readme), "omastore://"+strings.ToLower(name)) {
			r.add(CheckWarn, "Store link", "the README does not link to omastore://"+name,
				"add a store link and explain how to find the app on GitHub")
		} else {
			r.add(CheckOK, "Store link", "found in README", "")
		}
		if app.Changelog != "" {
			r.add(CheckOK, "Changelog", "root CHANGELOG.md appears on the app page", "")
		}
		if app.SysDeps != "" {
			r.add(CheckOK, "System dependencies", "parsed from PKGBUILD or .SRCINFO", "")
			if ix.CheckDependencies != nil {
				var set sysdeps.Set
				if err := json.Unmarshal([]byte(app.SysDeps), &set); err == nil {
					report, err := ix.CheckDependencies(ctx, set)
					if err != nil {
						r.add(CheckWarn, "Dependency availability", err.Error(), "check with omastore deps after indexing")
					} else {
						var unavailable []string
						for _, d := range report.Deps {
							if d.Status == sysdeps.StatusUnavailable {
								unavailable = append(unavailable, d.Spec)
							}
						}
						if len(unavailable) > 0 {
							r.add(CheckWarn, "Dependency availability", "not in configured pacman repositories: "+strings.Join(unavailable, ", "),
								"bundle these libraries or explain how users should install them")
						} else {
							r.add(CheckOK, "Dependency availability", "all declared packages are installed or available from pacman", "")
						}
					}
				}
			}
		} else {
			r.add(CheckWarn, "System dependencies", "none declared; confirm the release is portable",
				"if system packages are needed, commit .SRCINFO or a PKGBUILD")
		}
	}

	if app.Summary != "" {
		r.add(CheckOK, "Summary", app.Summary, "")
	} else {
		r.add(CheckWarn, "Summary", "empty", "fill in the repository description or summary in the manifest")
	}
	if len(repo.Topics) == 0 && m.MainCategory() == "" {
		r.add(CheckWarn, "Category", app.Category+" (inferred from the description)",
			"add topics to the repository or categories in the manifest")
	} else {
		r.add(CheckOK, "Category", app.Category, "")
	}
	if repo.License != "" {
		r.add(CheckOK, "License", repo.License, "")
	} else {
		r.add(CheckWarn, "License", "not detected", "add a LICENSE file")
	}

	if rel == nil {
		r.add(CheckFail, "Release", "no stable release (pre-releases and drafts do not count)",
			"publish a release with a Linux binary, e.g. myapp-1.0.0-x86_64-linux.tar.gz")
		r.SuggestedManifest = suggestManifest(repo, app, nil, "", m, found, nil)
		r.Prompt = buildPrompt(r)
		return r, nil
	}
	r.add(CheckOK, "Release", rel.Tag, "")
	if strings.TrimSpace(rel.Body) == "" {
		r.add(CheckWarn, "Release notes", "the latest release has no notes for the app page",
			"write a short user-facing summary of what changed")
	} else {
		r.add(CheckOK, "Release notes", "present", "")
	}

	if app.IconURL != "" {
		r.add(CheckOK, "Icon", app.IconURL, "")
	} else {
		r.add(CheckWarn, "Icon", "none found", "commit an SVG or PNG and declare icon in the manifest")
	}
	if n := len(app.Screenshots); n > 0 {
		r.add(CheckOK, "Screenshots", fmt.Sprintf("%d found", n), "")
	} else {
		r.add(CheckWarn, "Screenshots", "none found", "add images to the README or screenshots in the manifest")
	}
	if ix.ValidateImage != nil {
		if app.IconURL != "" {
			if _, err := ix.ValidateImage(ctx, app.IconURL); err != nil {
				r.add(CheckWarn, "Icon file", err.Error(), "publish a supported image no larger than 15 MiB")
			} else {
				r.add(CheckOK, "Icon file", "image can be displayed", "")
			}
		}
		for i, url := range app.Screenshots {
			if _, err := ix.ValidateImage(ctx, url); err != nil {
				r.add(CheckWarn, fmt.Sprintf("Screenshot %d", i+1), err.Error(),
					"publish a supported image no larger than 15 MiB")
			}
		}
	}

	goarch := ix.goarch()
	for arch, t := range m.Linux {
		if t.Asset == "" {
			continue
		}
		matched := false
		for _, a := range rel.Assets {
			if manifest.MatchAsset(t.Asset, rel.Tag, a.Name) {
				matched = true
				break
			}
		}
		if !matched {
			r.add(CheckWarn, "Declared asset", fmt.Sprintf("%q (%s) matches no file of %s: the app is not installable on %s",
				t.Asset, archLabel(arch), rel.Tag, archLabel(arch)), "fix the pattern; {version} is the tag without the v")
		}
	}
	names := make([]string, 0, len(rel.Assets))
	for _, a := range rel.Assets {
		names = append(names, a.Name)
	}
	if v := install.Admit(m, assets, goarch); v.Admitted {
		r.add(CheckOK, "Installable on "+archLabel(goarch), assetList(assets, goarch), "")
	} else {
		detail := v.Detail
		if len(names) > 0 {
			detail += "; release files: " + strings.Join(names, ", ")
		} else {
			detail += "; the release has no files"
		}
		fix := "publish myapp-<version>-" + archLabel(goarch) + "-linux.tar.gz, or declare the asset in the manifest"
		if v.Reason == install.ReasonNoTarget {
			fix = "declare asset and exec for " + archLabel(goarch) + " in omastore.toml, or remove strict"
		}
		r.add(CheckFail, "Installable on "+archLabel(goarch), detail, fix)
	}
	execs := map[string]string{} // executables the inspected packages really contain
	if ix.Inspect != nil {
		for _, arch := range []string{asset.ArchAMD64, asset.ArchARM64} {
			sel, ok := install.SelectAsset(assets, arch, m)
			if !ok {
				continue
			}
			info, err := ix.Inspect(ctx, sel, repo.Name, m, arch)
			item := "Package on " + archLabel(arch)
			if err != nil {
				r.add(CheckFail, item, err.Error(), "check the release asset and try again")
				continue
			}
			r.add(CheckOK, item, "executable: "+info.Executable, "")
			execs[arch] = info.Executable
			if info.DeclaredExecError != "" {
				status, fix := CheckWarn, "fix linux."+archLabel(arch)+".exec; the installer used its heuristic"
				if m.IsStrict() {
					status, fix = CheckFail, "fix linux."+archLabel(arch)+".exec; strict mode does not guess"
				}
				r.add(status, "Declared executable", info.DeclaredExecError, fix)
			}
			if !info.Verified {
				r.add(CheckWarn, "Checksum on "+archLabel(arch), "no verifiable checksum for the downloaded file",
					"publish a checksum or use GitHub's asset digest")
			}
			if info.WrongArch {
				r.add(CheckFail, "Architecture", item+" contains a binary for another architecture", "rebuild this release asset")
			}
			if len(info.Missing) > 0 {
				r.add(CheckWarn, "Libraries", strings.Join(info.Missing, ", ")+" are unavailable on this machine",
					"bundle the libraries or declare the required pacman packages in .SRCINFO")
			}
			if len(info.Services) > 0 {
				r.add(CheckOK, "Service executables", strings.Join(info.Services, ", ")+" found in package", "")
			}
		}
	}
	if len(m.Services) > 0 {
		r.add(CheckWarn, "Service runtime", "unit conflicts and startup need a real installation on the target machine",
			"install the app once and verify its user services with systemctl --user")
	}
	for _, arch := range []string{asset.ArchAMD64, asset.ArchARM64} {
		if arch == goarch {
			continue
		}
		if !hasArch(assets, arch) {
			r.add(CheckWarn, "Build for "+archLabel(arch), "no asset for this architecture",
				"add an "+archLabel(arch)+" build to the release workflow")
		}
	}
	var unverified []string
	for _, a := range assets {
		if !install.Verifiable(a) {
			unverified = append(unverified, a.Name)
		}
	}
	switch {
	case len(assets) == 0:
	case len(unverified) > 0:
		r.add(CheckWarn, "Checksum", "no sha256 for "+strings.Join(unverified, ", "),
			"publish checksums.txt; users are asked to confirm installs without one")
	default:
		r.add(CheckOK, "Checksum", "every asset has a verifiable sha256", "")
	}
	if len(assets) > 0 && ix.Provenance != nil {
		var attested []string
		for _, a := range assets {
			if a.Provenance != "" {
				attested = append(attested, a.Name)
			}
		}
		if len(attested) > 0 {
			r.add(CheckOK, "Build provenance", "verified for "+strings.Join(attested, ", "), "")
		} else {
			status := CheckWarn
			if m.IsStrict() {
				status = CheckFail
			}
			r.add(status, "Build provenance", "no verifiable GitHub attestation for the files OmaStore installs",
				"add actions/attest-build-provenance to the release workflow (id-token: write, attestations: write); "+
					"users who require provenance, or a strict manifest, cannot install it")
		}
	}
	r.SuggestedManifest = suggestManifest(repo, app, rel, goarch, m, found, execs)
	r.Executables = execs
	r.Prompt = buildPrompt(r)
	return r, nil
}

func archLabel(goarch string) string {
	switch goarch {
	case asset.ArchAMD64:
		return "x86_64"
	case asset.ArchARM64:
		return "aarch64"
	}
	return goarch
}

func hasArch(assets []store.Asset, arch string) bool {
	for _, a := range assets {
		if a.Arch == arch || a.Arch == "" {
			return true
		}
	}
	return false
}

func assetList(assets []store.Asset, goarch string) string {
	var out []string
	for _, a := range assets {
		if (asset.Info{Format: a.Format, Arch: a.Arch}).Installable(goarch) {
			out = append(out, a.Name)
		}
	}
	return strings.Join(out, ", ")
}

// suggestManifest writes a manifest for a repository that lacks a complete
// one: name, summary, icon, and one asset pattern per architecture with the
// version replaced by {version}. Empty when the published manifest already
// declares assets (a strict one must also declare exec). The asset comes from the release; the executable only from a package
// that was actually opened (execs), never guessed.
func suggestManifest(repo *github.Repo, app store.App, rel *github.Release, goarch string, m *manifest.Manifest, found bool, execs map[string]string) string {
	if found && len(m.Linux) > 0 && (!m.IsStrict() || m.DeclaresTarget()) {
		return ""
	}
	var b strings.Builder
	b.WriteString("# omastore.toml: every field is optional; declare what the store gets wrong.\n")
	b.WriteString("kind = \"app\"\n")
	if app.Name != "" {
		fmt.Fprintf(&b, "name = %s\n", tomlString(app.Name))
	}
	if app.Summary != "" {
		fmt.Fprintf(&b, "summary = %s\n", tomlString(app.Summary))
	}
	prefix := "https://raw.githubusercontent.com/" + repo.FullName + "/"
	if p, ok := strings.CutPrefix(app.IconURL, prefix); ok {
		if _, path, ok := strings.Cut(p, "/"); ok {
			fmt.Fprintf(&b, "icon = %s\n", tomlString(path))
		}
	}
	if rel == nil {
		return b.String()
	}
	version := strings.TrimPrefix(strings.TrimPrefix(rel.Tag, "v"), "V")
	best := map[string]store.Asset{}
	for _, a := range releaseAssets(rel, nil) {
		if a.Arch == "" {
			continue
		}
		if cur, ok := best[a.Arch]; !ok || asset.FormatRank(a.Format) < asset.FormatRank(cur.Format) {
			best[a.Arch] = a
		}
	}
	arches := make([]string, 0, len(best))
	for arch := range best {
		arches = append(arches, arch)
	}
	sort.Strings(arches)
	for _, arch := range arches {
		pattern := best[arch].Name
		if version != "" {
			pattern = strings.ReplaceAll(pattern, version, "{version}")
		}
		fmt.Fprintf(&b, "\n[linux.%s]\nasset = %s\n", archLabel(arch), tomlString(pattern))
		if x := execs[arch]; x != "" {
			if version != "" {
				x = strings.ReplaceAll(x, version, "{version}")
			}
			fmt.Fprintf(&b, "exec = %s\n", tomlString(x))
		} else {
			b.WriteString("# exec = \"path/to/executable\"  # the executable inside the package\n")
		}
	}
	return b.String()
}

// tomlString quotes s as a TOML basic string.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
