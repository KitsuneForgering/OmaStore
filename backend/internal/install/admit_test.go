package install

import (
	"context"
	"errors"
	"testing"

	"github.com/KitsuneForgering/OmaStore/backend/internal/asset"
	"github.com/KitsuneForgering/OmaStore/backend/internal/manifest"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
)

func TestAdmit(t *testing.T) {
	assets := []store.Asset{{Tag: "v1", Name: "app-1-x86_64.tar.gz", Arch: asset.ArchAMD64, Format: asset.FormatTarGz}}
	app := func(strict bool, l map[string]manifest.Target) *manifest.Manifest {
		return &manifest.Manifest{Kind: manifest.KindApp, Strict: strict, Linux: l}
	}
	full := map[string]manifest.Target{"amd64": {Asset: "app-{version}-x86_64.tar.gz", Exec: "app"}}
	cases := []struct {
		name   string
		m      *manifest.Manifest
		assets []store.Asset
		want   Reason
	}{
		{"no manifest", nil, assets, ReasonNone},
		{"empty manifest", app(false, nil), assets, ReasonNone},
		{"no release file", app(false, nil), nil, ReasonNoAsset},
		{"asset not in release", app(false, map[string]manifest.Target{"amd64": {Asset: "other-*"}}), assets, ReasonNoAsset},
		{"strict empty", app(true, nil), assets, ReasonNoTarget},
		{"strict asset only", app(true, map[string]manifest.Target{"amd64": {Asset: "app-*"}}), assets, ReasonNoTarget},
		{"strict exec only", app(true, map[string]manifest.Target{"amd64": {Exec: "app"}}), assets, ReasonNoTarget},
		{"strict declared", app(true, full), assets, ReasonNone},
	}
	for _, c := range cases {
		v := Admit(c.m, c.assets, "amd64")
		if v.Reason != c.want || v.Admitted != (c.want == ReasonNone) {
			t.Errorf("%s: %+v, want reason %q", c.name, v, c.want)
		}
		if !v.Admitted && v.Detail == "" {
			t.Errorf("%s: a refusal must say why", c.name)
		}
	}
}

// Strict mode: provenance is required even with the user's setting off, and a
// wrong exec is not replaced by a guess.
func TestStrictManifest(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.publish(t, "v1", appTarGz(t, "1"), asset.FormatTarGz, true)
	setStrict := func(exec string) {
		d, err := e.st.GetApp(ctx, "acme/omaphoto")
		if err != nil {
			t.Fatal(err)
		}
		d.App.Manifest = (&manifest.Manifest{Kind: manifest.KindApp, Strict: true,
			Linux: map[string]manifest.Target{"amd64": {Asset: d.Assets[0].Name, Exec: exec}}}).Encode()
		if err := e.st.SaveIndexed(ctx, d.Repo, d.App, d.Assets); err != nil {
			t.Fatal(err)
		}
	}
	att := &fakeAttest{}
	e.in.Attestations, e.in.Provenance = att, fakeVerifier{ok: true}

	setStrict("omaphoto-1/omaphoto")
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); !errors.Is(err, ErrNoProvenance) {
		t.Fatalf("strict without attestation: %v", err)
	}
	att.bundles = [][]byte{[]byte("{}")}
	setStrict("wrong/path")
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); !errors.Is(err, ErrNoExecutable) {
		t.Fatalf("strict with a wrong exec: %v", err)
	}
	assertClean(t, e)
	setStrict("omaphoto-1/omaphoto")
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); err != nil {
		t.Fatalf("strict install: %v", err)
	}
}

// An installed app whose author turns strict without meeting it stays listed
// and removable, but is not updated.
func TestLegacyInstalledAppStaysManageable(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.publish(t, "v1.0.0", appTarGz(t, "1"), asset.FormatTarGz, true)
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); err != nil {
		t.Fatal(err)
	}

	e.publish(t, "v2.0.0", appTarGz(t, "2"), asset.FormatTarGz, true)
	d, _ := e.st.GetApp(ctx, "acme/omaphoto")
	d.App.Manifest = (&manifest.Manifest{Kind: manifest.KindApp, Strict: true}).Encode()
	d.App.Installable = false
	if err := e.st.SaveIndexed(ctx, d.Repo, d.App, d.Assets); err != nil {
		t.Fatal(err)
	}

	list, err := e.st.ListApps(ctx, store.Filter{InstalledOnly: true})
	if err != nil || len(list) != 1 || list[0].InstalledVersion != "v1.0.0" {
		t.Fatalf("installed list = %+v, %v", list, err)
	}
	if _, err := e.in.Update(ctx, "acme/omaphoto", Options{}); !errors.Is(err, ErrNotInstallable) {
		t.Fatalf("update = %v, want ErrNotInstallable", err)
	}
	// The stored flag is only a hint: a stale true does not bypass the rule.
	d.App.Installable = true
	e.st.SaveIndexed(ctx, d.Repo, d.App, d.Assets)
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); !errors.Is(err, ErrNotInstallable) {
		t.Fatalf("install with stale flag = %v, want ErrNotInstallable", err)
	}
	if err := e.in.Uninstall(ctx, "acme/omaphoto", false); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
}
