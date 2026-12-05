package install

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/KitsuneForgering/OmaStore/backend/internal/provenance"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
)

// AttestationSource lists the attestation bundles GitHub holds for a digest.
type AttestationSource interface {
	Attestations(ctx context.Context, fullName, digest string) ([][]byte, error)
}

// ProvenanceChecker verifies one bundle (provenance.Verifier). Errors other
// than provenance.ErrNotVerified mean the check could not run.
type ProvenanceChecker interface {
	Verify(bundle []byte, repo, sha256Hex string) (provenance.Result, error)
}

// freshProvenance fetches and verifies the attestation of sel now. It returns
// the verified result as JSON, or "" when no attestation proves the file (or
// the asset has no sha256 digest to look it up by, or no verifier is
// configured). An error means the check could not run.
func (in *Installer) freshProvenance(ctx context.Context, repo string, sel store.Asset) (string, error) {
	hexsum, ok := strings.CutPrefix(sel.Digest, "sha256:")
	if !ok || in.Attestations == nil || in.Provenance == nil {
		return "", nil
	}
	bundles, err := in.Attestations.Attestations(ctx, repo, sel.Digest)
	if err != nil {
		return "", err
	}
	for _, b := range bundles {
		res, err := in.Provenance.Verify(b, repo, hexsum)
		if errors.Is(err, provenance.ErrNotVerified) {
			continue
		}
		if err != nil {
			return "", err
		}
		enc, err := json.Marshal(res)
		if err != nil {
			return "", err
		}
		return string(enc), nil
	}
	return "", nil
}
