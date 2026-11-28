package install

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The refresh timer of an installation made by install.sh: it refreshes the
// catalog and runs the automatic updates at midnight and noon. A package ships
// the same units (packaging/systemd; a test keeps them equal) and leaves
// enabling them to the user.

const (
	refreshTimerName   = "omastore-index.timer"
	refreshServiceName = "omastore-index.service"
	// unitMarker opens the units OmaStore wrote; install.sh --uninstall
	// removes only those.
	unitMarker = "# omastore-managed\n"
	// timerStamp in the self directory: the timer was set up once. Disabling
	// or removing it afterwards is the user's choice and stays.
	timerStamp = ".timer"
)

const refreshServiceUnit = `[Unit]
Description=Refresh the OmaStore catalog and update the installed apps
Documentation=https://github.com/KitsuneForgering/OmaStore
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/bin/omastore index
# With automatic updates on (the default; omastore auto-update off), installs
# the updates that can be verified; the rest is notified once per set.
ExecStartPost=/usr/bin/omastore update --auto --notify
NoNewPrivileges=yes
Nice=10
IOSchedulingClass=idle
`

const refreshTimerUnit = `[Unit]
Description=OmaStore catalog refresh at midnight and noon
Documentation=https://github.com/KitsuneForgering/OmaStore

[Timer]
OnCalendar=*-*-* 00,12:00:00
Persistent=true
RandomizedDelaySec=5min

[Install]
WantedBy=timers.target
`

// EnsureRefreshTimer writes and enables the refresh timer the first time an
// installation made by install.sh runs, and afterwards only keeps the units it
// wrote current. Units it did not write (including a masked timer) are left
// alone. A failure before the timer is enabled is retried on the next call.
func (in *Installer) EnsureRefreshTimer(ctx context.Context, cur SelfInstall) error {
	if cur.Mode != SelfManaged {
		return nil
	}
	dir := in.Paths.UserUnits
	if !within(in.Paths.Home, dir) {
		return ErrOutsideHome
	}
	cli, err := quoteSystemdPath(filepath.Join(in.Paths.BinDir, "omastore"))
	if err != nil {
		return err
	}
	_, err = os.Stat(filepath.Join(cur.Root, timerStamp))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	setUp := err == nil

	var stale []string
	content := map[string][]byte{
		refreshServiceName: []byte(unitMarker + strings.ReplaceAll(refreshServiceUnit, "/usr/bin/omastore", cli)),
		refreshTimerName:   []byte(unitMarker + refreshTimerUnit),
	}
	for name, want := range content {
		path := filepath.Join(dir, name)
		st, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			if setUp {
				return nil // removed by the user
			}
			stale = append(stale, path)
			continue
		}
		if err != nil {
			return err
		}
		if !st.Mode().IsRegular() {
			return nil // masked or linked by the user
		}
		have, err := readSmall(path)
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(have, []byte(unitMarker)) {
			return nil // the user's own unit
		}
		if !bytes.Equal(have, want) {
			stale = append(stale, path)
		}
	}
	if setUp && len(stale) == 0 {
		return nil
	}
	if !setUp {
		// Without a systemd user manager nothing is written.
		if err := in.daemonReload(ctx); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, path := range stale {
		if err := os.WriteFile(path, content[filepath.Base(path)], 0o644); err != nil {
			return err
		}
	}
	if err := in.daemonReload(ctx); err != nil {
		return err
	}
	if setUp {
		return nil
	}
	if _, err := in.userSystemctl(ctx, "enable", "--now", refreshTimerName); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(cur.Root, timerStamp), nil, 0o644)
}
