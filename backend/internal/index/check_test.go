package index

import (
	"context"
	"strings"
	"testing"

	"github.com/KitsuneForgering/OmaStore/backend/internal/asset"
	"github.com/KitsuneForgering/OmaStore/backend/internal/github"
	"github.com/KitsuneForgering/OmaStore/backend/internal/install"
	"github.com/KitsuneForgering/OmaStore/backend/internal/manifest"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
	"github.com/KitsuneForgering/OmaStore/backend/internal/sysdeps"
)

func checkOf(r *Report, item string) (Check, bool) {
	for _, c := range r.Checks {
		if strings.HasPrefix(c.Item, item) {
			return c, true
		}
	}
	return Check{}, false
}

func TestCheckCompatibleRepoWritesNothing(t *testing.T) {
	ix, _, st := setup(t)
	r, err := ix.Check(context.Background(), "acme/omaphoto", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Compatible() {
		t.Errorf("checks = %+v", r.Checks)
	}
	if c, _ := checkOf(r, "Installable on x86_64"); c.Status != CheckOK {
		t.Errorf("installable = %+v", c)
	}
	if c, _ := checkOf(r, "Checksum"); c.Status != CheckOK {
		t.Errorf("checksum = %+v", c)
	}
	if r.Name != "OmaPhoto" || r.Tag != "v1.0.0" || len(r.Screenshots) == 0 {
		t.Errorf("report = %+v", r)
	}
	if names, _ := st.RepoNames(context.Background()); len(names) != 0 {
		t.Errorf("Check wrote to the database: %v", names)
	}
}

func TestCheckWithoutManifestSuggestsOne(t *testing.T) {
	ix, gh, _ := setup(t)
	gh.repos["acme/omaphoto"].noToml = true
	r, err := ix.Check(context.Background(), "acme/omaphoto", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Compatible() {
		t.Error("a repository without omastore.toml must not be compatible")
	}
	if c, _ := checkOf(r, "omastore.toml"); c.Status != CheckFail {
		t.Errorf("manifest = %+v", c)
	}
	s := r.SuggestedManifest
	for _, want := range []string{`name = "OmaPhoto"`, `icon = "assets/icon.svg"`, "[linux.x86_64]",
		`asset = "omaphoto-{version}-x86_64-linux.tar.gz"`, "[linux.aarch64]"} {
		if !strings.Contains(s, want) {
			t.Errorf("suggestion lacks %q:\n%s", want, s)
		}
	}
	m, problems, err := manifest.Parse([]byte(s), true)
	if err != nil || len(problems) > 0 || m == nil {
		t.Fatalf("suggestion does not lint: %v %v\n%s", err, problems, s)
	}
	// The executable is never guessed: without an inspected package the
	// suggestion asks the author for it instead of inventing a path.
	if !strings.Contains(s, "# exec =") || m.DeclaresTarget() {
		t.Errorf("the suggestion must leave exec to the author:\n%s", s)
	}
	if tg, _ := m.Target(asset.ArchAMD64); !manifest.MatchAsset(tg.Asset, "v1.0.0", "omaphoto-1.0.0-x86_64-linux.tar.gz") {
		t.Errorf("pattern %q does not match the release", tg.Asset)
	}
}

func TestCheckOverrideAndFailures(t *testing.T) {
	ix, gh, _ := setup(t)
	ctx := context.Background()

	theme := `kind = "theme"`
	r, err := ix.Check(ctx, "acme/omaphoto", &theme)
	if err != nil {
		t.Fatal(err)
	}
	if c, _ := checkOf(r, "Kind"); c.Status != CheckFail {
		t.Errorf("theme: %+v", r.Checks)
	}

	unknown := "icone = \"x.svg\"\n" + photoRepo().toml
	r, _ = ix.Check(ctx, "acme/omaphoto", &unknown)
	if c, _ := checkOf(r, "omastore.toml"); c.Status != CheckWarn {
		t.Errorf("unknown field: %+v", r.Checks)
	}
	if !r.Compatible() {
		t.Errorf("an unknown field only warns: %+v", r.Checks)
	}

	r, _ = ix.Check(ctx, "acme/omalib", nil)
	if c, _ := checkOf(r, "Installable"); c.Status != CheckFail || !strings.Contains(c.Detail, "omalib-0.1.deb") {
		t.Errorf("no binary: %+v", c)
	}

	gh.repos["acme/norel"] = &fakeRepo{repo: github.Repo{FullName: "acme/norel", Name: "norel", PushedAt: t0}, sha: "x"}
	r, _ = ix.Check(ctx, "acme/norel", nil)
	if c, _ := checkOf(r, "Release"); c.Status != CheckFail {
		t.Errorf("no release: %+v", r.Checks)
	}

	r, _ = ix.Check(ctx, "acme/missing", nil)
	if c, _ := checkOf(r, "Repository"); c.Status != CheckFail {
		t.Errorf("missing: %+v", r.Checks)
	}

	gh.rate = true
	if _, err := ix.Check(ctx, "acme/omaphoto", nil); err == nil {
		t.Error("a rate limit must be an error, not a report")
	}
}

func TestSuggestManifestKeepsDeclaredAssets(t *testing.T) {
	m := &manifest.Manifest{Kind: manifest.KindApp, Linux: map[string]manifest.Target{asset.ArchAMD64: {Asset: "x", Exec: "x"}}}
	if s := suggestManifest(&github.Repo{FullName: "a/b"}, store.App{}, nil, asset.ArchAMD64, m, true, nil); s != "" {
		t.Errorf("suggestion for a complete manifest: %q", s)
	}
	if got := tomlString("a\"b\\c\n"); got != `"a\"b\\c\u000A"` {
		t.Errorf("tomlString = %s", got)
	}
}

func TestCheckLocalManifestAndDiscovery(t *testing.T) {
	ix, gh, _ := setup(t)
	ctx := context.Background()
	r, err := ix.Check(ctx, "acme/omaphoto", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.LocalManifest {
		t.Error("published manifest reported as local")
	}
	if c, _ := checkOf(r, "Discovery"); c.Status != CheckOK {
		t.Errorf("with the omarchy topic: %+v", c)
	}

	// An empty local manifest is an opt-in too, and is not the published one.
	gh.repos["acme/omaphoto"].noToml = true
	gh.repos["acme/omaphoto"].repo.Topics = []string{"photo"}
	empty := ""
	r, err = ix.Check(ctx, "acme/omaphoto", &empty)
	if err != nil {
		t.Fatal(err)
	}
	if !r.LocalManifest || r.Compatible() {
		t.Errorf("an empty manifest opts in but declares no asset/exec, so it is not compatible: %+v", r.Checks)
	}
	declared := photoRepo().toml
	r, err = ix.Check(ctx, "acme/omaphoto", &declared)
	if err != nil {
		t.Fatal(err)
	}
	if !r.LocalManifest || !r.Compatible() {
		t.Errorf("local=%v compatible=%v checks=%+v", r.LocalManifest, r.Compatible(), r.Checks)
	}
	if c, _ := checkOf(r, "Discovery"); c.Status != CheckWarn || !strings.Contains(c.Fix, "omarchy") {
		t.Errorf("without the topic: %+v", c)
	}
}

func TestCheckReportsPackageAndImageFailures(t *testing.T) {
	ix, _, _ := setup(t)
	ix.Inspect = func(_ context.Context, _ store.Asset, _ string, _ *manifest.Manifest, arch string) (install.Inspection, error) {
		if arch == asset.ArchAMD64 {
			return install.Inspection{}, &install.InspectionError{Stage: "package", Err: install.ErrNoExecutable}
		}
		return install.Inspection{Executable: "bin/omaphoto", Verified: true}, nil
	}
	ix.ValidateImage = func(_ context.Context, _ string) (string, error) {
		return "", install.ErrUnsafePath
	}
	r, err := ix.Check(context.Background(), "acme/omaphoto", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Compatible() {
		t.Fatalf("missing executable should fail: %+v", r.Checks)
	}
	if c, _ := checkOf(r, "Package on x86_64"); c.Status != CheckFail {
		t.Errorf("package = %+v", c)
	}
	if c, _ := checkOf(r, "Icon file"); c.Status != CheckWarn {
		t.Errorf("icon = %+v", c)
	}
}

func TestCheckReportsUnavailableSystemDependency(t *testing.T) {
	ix, gh, _ := setup(t)
	rp := gh.repos["acme/omaphoto"]
	rp.files = append(rp.files, ".SRCINFO")
	rp.extra[".SRCINFO"] = "pkgbase = omaphoto\npkgname = omaphoto\ndepends = missing-lib\n"
	ix.CheckDependencies = func(_ context.Context, set sysdeps.Set) (sysdeps.Report, error) {
		if len(set.Deps) != 1 || set.Deps[0].Spec != "missing-lib" {
			t.Fatalf("unexpected dependencies: %+v", set)
		}
		return sysdeps.Report{Deps: []sysdeps.DepState{{Dep: set.Deps[0], Status: sysdeps.StatusUnavailable}}}, nil
	}
	r, err := ix.Check(context.Background(), "acme/omaphoto", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c, _ := checkOf(r, "Dependency availability"); c.Status != CheckWarn || !strings.Contains(c.Detail, "missing-lib") {
		t.Errorf("availability = %+v", c)
	}
}

func TestCheckPromptStatesOnlyConfirmedFacts(t *testing.T) {
	ix, _, _ := setup(t)
	ctx := context.Background()
	r, err := ix.Check(ctx, "acme/omalib", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"acme/omalib", "omalib-0.1.deb", "[FAILS] Installable on x86_64",
		"Do not invent executable paths", "omastore check acme/omalib"} {
		if !strings.Contains(r.Prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, r.Prompt)
		}
	}
	if strings.Contains(r.Prompt, "Executable found inside") {
		t.Errorf("no package was opened, so no executable can be claimed:\n%s", r.Prompt)
	}

	// With a package inspected, its real executable is stated.
	ix.Inspect = func(context.Context, store.Asset, string, *manifest.Manifest, string) (install.Inspection, error) {
		return install.Inspection{Executable: "bin/omaphoto", Verified: true}, nil
	}
	nomanifest := ""
	r, err = ix.Check(ctx, "acme/omaphoto", &nomanifest)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Prompt, "Executable found inside the x86_64 package: bin/omaphoto") ||
		!strings.Contains(r.Prompt, `exec = "bin/omaphoto"`) {
		t.Errorf("confirmed executable missing:\n%s", r.Prompt)
	}
}

func TestCheckPromptEmptyWhenNothingToFix(t *testing.T) {
	if p := buildPrompt(&Report{Repo: "a/b", Checks: []Check{{Status: CheckOK, Item: "x"}}}); p != "" {
		t.Errorf("prompt = %q", p)
	}
}

func TestCheckPromptAsksOnlyForWhatIsWrong(t *testing.T) {
	r := &Report{Repo: "a/b", Tag: "v1", Assets: []store.Asset{{Name: "b.tar.gz"}},
		Checks: []Check{{Status: CheckFail, Item: "omastore.toml", Detail: "missing"}}}
	if p := buildPrompt(r); strings.Contains(p, "release workflow") {
		t.Errorf("a healthy release must be left alone:\n%s", p)
	}
	r.Checks = append(r.Checks, Check{Status: CheckWarn, Item: "Build provenance", Detail: "none"})
	if p := buildPrompt(r); !strings.Contains(p, "2. Add build provenance") || strings.Contains(p, "must publish") {
		t.Errorf("only the provenance step was expected:\n%s", p)
	}
}
