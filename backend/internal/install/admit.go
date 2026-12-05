package install

import (
	"fmt"

	"github.com/KitsuneForgering/OmaStore/backend/internal/manifest"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
)

// Reason says why an app is not admitted as installable.
type Reason string

const (
	ReasonNone     Reason = ""
	ReasonNoTarget Reason = "no-target" // strict manifest lacks asset or exec for the architecture
	ReasonNoAsset  Reason = "no-asset"  // no file of the latest release fits
)

// Verdict is the one eligibility decision shared by indexing (what Discover
// lists), snapshot import, check and installation/update. The database stores
// Admitted for queries, but Install calls Admit again with current data.
type Verdict struct {
	Admitted bool
	Reason   Reason
	Detail   string
	// Asset is the file an install would use (valid when Admitted).
	Asset store.Asset
}

// Admit decides whether an app may be offered for goarch. By default the
// declared asset is used, or one is picked by the rules of SelectAsset. A
// strict manifest also requires asset and exec to be declared.
func Admit(m *manifest.Manifest, assets []store.Asset, goarch string) Verdict {
	t, _ := m.Target(goarch)
	if m.IsStrict() && (t.Asset == "" || t.Exec == "") {
		return Verdict{Reason: ReasonNoTarget,
			Detail: fmt.Sprintf("strict = true: omastore.toml must declare asset and exec under [linux.%s]", goarch)}
	}
	sel, ok := SelectAsset(assets, goarch, m)
	if !ok {
		detail := "no Linux binary for this architecture"
		if t.Asset != "" {
			detail = fmt.Sprintf("asset %q is not in the latest release for %s", t.Asset, goarch)
		}
		return Verdict{Reason: ReasonNoAsset, Detail: detail}
	}
	return Verdict{Admitted: true, Asset: sel}
}
