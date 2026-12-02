package install

import (
	"fmt"

	"github.com/KitsuneForgering/OmaStore/backend/internal/manifest"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
)

// Reason says why an app is not admitted as installable.
type Reason string

const (
	ReasonNone       Reason = ""
	ReasonNoManifest Reason = "no-manifest" // no app omastore.toml
	ReasonNoTarget   Reason = "no-target"   // manifest lacks asset or exec for the architecture
	ReasonNoAsset    Reason = "no-asset"    // declared asset is not in the latest release
)

// Verdict is the one eligibility decision shared by indexing (what Discover
// lists), snapshot import and installation/update. The database stores
// Admitted for queries, but Install calls Admit again with current data.
type Verdict struct {
	Admitted bool
	Reason   Reason
	Detail   string
	// Asset is the file an install would use (valid when Admitted).
	Asset store.Asset
}

// Admit decides whether an app may be offered for goarch: its manifest must
// be an app manifest declaring both the release asset and the executable for
// that architecture, and the asset must exist in the latest release.
// Presentation fields stay optional.
func Admit(m *manifest.Manifest, assets []store.Asset, goarch string) Verdict {
	if !m.IsApp() {
		return Verdict{Reason: ReasonNoManifest, Detail: "the repository has no app omastore.toml"}
	}
	t, ok := m.Target(goarch)
	if !ok || t.Asset == "" || t.Exec == "" {
		return Verdict{Reason: ReasonNoTarget,
			Detail: fmt.Sprintf("omastore.toml must declare asset and exec under [linux.%s]", goarch)}
	}
	sel, ok := SelectAsset(assets, goarch, m)
	if !ok {
		return Verdict{Reason: ReasonNoAsset,
			Detail: fmt.Sprintf("asset %q is not in the latest release for %s", t.Asset, goarch)}
	}
	return Verdict{Admitted: true, Asset: sel}
}
