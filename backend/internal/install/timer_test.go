package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KitsuneForgering/OmaStore/backend/internal/xdg"
)

type timerFixture struct {
	in             *Installer
	cur            SelfInstall
	calls          []string
	fail           string
	service, timer string
}

func newTimerFixture(t *testing.T) *timerFixture {
	t.Helper()
	home := t.TempDir()
	f := &timerFixture{in: &Installer{Paths: xdg.Paths{Home: home,
		BinDir:    filepath.Join(home, ".local", "bin"),
		UserUnits: filepath.Join(home, ".config", "systemd", "user")}}}
	f.cur = SelfInstall{Mode: SelfManaged, Version: "1.0.0", Root: filepath.Join(home, "self")}
	if err := os.MkdirAll(f.cur.Root, 0o755); err != nil {
		t.Fatal(err)
	}
	f.in.systemctl = func(_ context.Context, args ...string) (string, error) {
		call := strings.Join(args, " ")
		f.calls = append(f.calls, call)
		if f.fail != "" && strings.HasPrefix(call, f.fail) {
			return "", errors.New("systemctl failed")
		}
		return "", nil
	}
	f.service = filepath.Join(f.in.Paths.UserUnits, "omastore-index.service")
	f.timer = filepath.Join(f.in.Paths.UserUnits, "omastore-index.timer")
	return f
}

func (f *timerFixture) ensure(t *testing.T) {
	t.Helper()
	f.calls = nil
	if err := f.in.EnsureRefreshTimer(context.Background(), f.cur); err != nil {
		t.Fatal(err)
	}
}

const enableTimer = "enable --now omastore-index.timer"

func TestRefreshTimerMatchesPackagedUnits(t *testing.T) {
	f := newTimerFixture(t)
	f.ensure(t)
	cli := `"` + filepath.Join(f.in.Paths.BinDir, "omastore") + `"`
	for path, name := range map[string]string{f.service: "omastore-index.service", f.timer: "omastore-index.timer"} {
		packaged, err := os.ReadFile(filepath.Join("..", "..", "..", "packaging", "systemd", name))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := "# omastore-managed\n" + strings.ReplaceAll(string(packaged), "/usr/bin/omastore", cli)
		if string(got) != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
		}
	}
	if !strings.Contains(refreshTimerUnit, "OnCalendar=*-*-* 00,12:00:00\n") {
		t.Error("the timer must run at midnight and noon")
	}
}

func TestRefreshTimerEnabledOnce(t *testing.T) {
	f := newTimerFixture(t)
	f.ensure(t)
	if !slices.Contains(f.calls, enableTimer) {
		t.Fatalf("calls = %q", f.calls)
	}
	// A timer the user disabled stays disabled.
	f.ensure(t)
	if len(f.calls) != 0 {
		t.Fatalf("second start ran systemctl: %q", f.calls)
	}
	// A unit the user removed stays removed.
	if err := os.Remove(f.timer); err != nil {
		t.Fatal(err)
	}
	f.ensure(t)
	if _, err := os.Stat(f.timer); !os.IsNotExist(err) {
		t.Fatal("removed timer was created again")
	}
}

func TestRefreshTimerUpdatesItsOwnUnits(t *testing.T) {
	f := newTimerFixture(t)
	f.ensure(t)
	if err := os.WriteFile(f.timer, []byte("# omastore-managed\n[Timer]\nOnCalendar=daily\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.ensure(t)
	b, _ := os.ReadFile(f.timer)
	if !strings.Contains(string(b), "00,12:00:00") || !slices.Contains(f.calls, "daemon-reload") ||
		slices.Contains(f.calls, enableTimer) {
		t.Fatalf("timer = %s, calls = %q", b, f.calls)
	}
}

func TestRefreshTimerLeavesUserUnitsAlone(t *testing.T) {
	for name, create := range map[string]func(path string) error{
		"own file": func(p string) error { return os.WriteFile(p, []byte("[Timer]\n"), 0o644) },
		"masked":   func(p string) error { return os.Symlink("/dev/null", p) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newTimerFixture(t)
			if err := os.MkdirAll(f.in.Paths.UserUnits, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := create(f.timer); err != nil {
				t.Fatal(err)
			}
			f.ensure(t)
			if _, err := os.Lstat(f.service); !os.IsNotExist(err) || len(f.calls) != 0 {
				t.Fatalf("service written or systemctl ran: %v %q", err, f.calls)
			}
		})
	}
}

func TestRefreshTimerRetriesAfterFailure(t *testing.T) {
	for _, fail := range []string{"daemon-reload", "enable"} {
		f := newTimerFixture(t)
		f.fail = fail
		if err := f.in.EnsureRefreshTimer(context.Background(), f.cur); err == nil {
			t.Fatalf("%s failure not reported", fail)
		}
		f.fail = ""
		f.ensure(t)
		if !slices.Contains(f.calls, enableTimer) {
			t.Fatalf("after a failed %s, calls = %q", fail, f.calls)
		}
	}
}

func TestRefreshTimerOnlyForSelfManagedInstalls(t *testing.T) {
	for _, mode := range []string{SelfPackage, SelfDev} {
		f := newTimerFixture(t)
		f.cur.Mode = mode
		f.ensure(t)
		if _, err := os.Stat(f.timer); !os.IsNotExist(err) || len(f.calls) != 0 {
			t.Fatalf("%s: timer created", mode)
		}
	}
}
