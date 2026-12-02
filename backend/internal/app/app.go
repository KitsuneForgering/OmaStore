// Package app wires the backend dependencies (paths, database, GitHub client,
// indexer and installer), shared by the CLI and the daemon.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/KitsuneForgering/OmaStore/backend/internal/github"
	"github.com/KitsuneForgering/OmaStore/backend/internal/gitrepo"
	"github.com/KitsuneForgering/OmaStore/backend/internal/imagecache"
	"github.com/KitsuneForgering/OmaStore/backend/internal/index"
	"github.com/KitsuneForgering/OmaStore/backend/internal/install"
	"github.com/KitsuneForgering/OmaStore/backend/internal/provenance"
	"github.com/KitsuneForgering/OmaStore/backend/internal/store"
	"github.com/KitsuneForgering/OmaStore/backend/internal/sysdeps"
	"github.com/KitsuneForgering/OmaStore/backend/internal/xdg"
)

// App groups the backend services.
type App struct {
	Paths     xdg.Paths
	Store     *store.Store
	GitHub    *github.Client
	Indexer   *index.Indexer
	Installer *install.Installer
	Images    *imagecache.Cache
	Pacman    *sysdeps.Pacman
	Log       *slog.Logger

	search searchCache
	self   selfCache
}

// Open resolves the XDG paths, opens the database and creates the services.
func Open(ctx context.Context, log *slog.Logger) (*App, error) {
	if log == nil {
		log = slog.Default()
	}
	paths, err := xdg.Resolve()
	if err != nil {
		return nil, err
	}
	if err := paths.Ensure(); err != nil {
		return nil, err
	}
	st, err := store.Open(ctx, paths.DB)
	if err != nil {
		return nil, err
	}
	token := github.TokenFromEnv(ctx)
	if token == "" {
		log.Info("no GitHub token; using anonymous access (limit of 60 req/h)")
	}
	gh, err := github.New(github.Options{Token: token})
	if err != nil {
		st.Close()
		return nil, err
	}
	inst, err := install.New(st, paths)
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("installer: %w", err)
	}
	inst.Log = log
	prov := &provenance.Lazy{CacheDir: filepath.Join(paths.CacheDir, "sigstore")}
	inst.Attestations = gh
	inst.Provenance = prov
	a := &App{
		Paths:  paths,
		Store:  st,
		GitHub: gh,
		Indexer: &index.Indexer{
			GH:       gh,
			Store:    st,
			Repos:    &gitrepo.Cache{Dir: paths.ReposDir},
			LockPath: filepath.Join(paths.DataDir, "index.lock"),
			Log:      log,
			// Sigstore's trust root (TUF) is cached beside the other caches.
			Provenance: prov,
			Blocklist:  index.DefaultBlocklist,
		},
		Installer: inst,
		Images:    &imagecache.Cache{Dir: paths.ImagesDir},
		Pacman:    &sysdeps.Pacman{},
		Log:       log,
	}
	a.Indexer.Snapshot = snapshotFetcher{URL: snapshotURL, HTTP: snapshotClient, Lister: gh, Verifier: prov}.Fetch
	a.Indexer.Inspect = inst.Inspect
	a.Indexer.ValidateImage = a.Images.Get
	a.Indexer.CheckDependencies = a.Pacman.Check
	return a, nil
}

// Close releases the resources.
func (a *App) Close() error { return a.Store.Close() }
