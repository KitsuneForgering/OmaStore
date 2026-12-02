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
	app := func(l map[string]manifest.Target) *manifest.Manifest {
		return &manifest.Manifest{Kind: manifest.KindApp, Linux: l}
	}
	cases := []struct {
		name   string
		m      *manifest.Manifest
		assets []store.Asset
		want   Reason
	}{
		{"no manifest", nil, assets, ReasonNoManifest},
		{"theme", &manifest.Manifest{Kind: "theme"}, assets, ReasonNoManifest},
		{"empty app manifest", app(nil), assets, ReasonNoTarget},
		{"asset only", app(map[string]manifest.Target{"amd64": {Asset: "app-{version}-x86_64.tar.gz"}}), assets, ReasonNoTarget},
		{"exec only", app(map[string]manifest.Target{"amd64": {Exec: "app"}}), assets, ReasonNoTarget},
		{"other architecture", app(map[string]manifest.Target{"arm64": {Asset: "a", Exec: "a"}}), assets, ReasonNoTarget},
		{"asset not in release", app(map[string]manifest.Target{"amd64": {Asset: "other-*", Exec: "app"}}), assets, ReasonNoAsset},
		{"declared", app(map[string]manifest.Target{"amd64": {Asset: "app-{version}-x86_64.tar.gz", Exec: "app"}}), assets, ReasonNone},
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

// An app installed before the rule stays listed and removable, but it is not
// installed again or updated until it meets the rule.
func TestLegacyInstalledAppStaysManageable(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.publish(t, "v1.0.0", appTarGz(t, "1"), asset.FormatTarGz, true)
	if _, err := e.in.Install(ctx, "acme/omaphoto", Options{}); err != nil {
		t.Fatal(err)
	}

	// The next release comes without a declared target.
	e.publish(t, "v2.0.0", appTarGz(t, "2"), asset.FormatTarGz, true)
	d, _ := e.st.GetApp(ctx, "acme/omaphoto")
	d.App.Manifest = (&manifest.Manifest{Kind: manifest.KindApp}).Encode()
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
