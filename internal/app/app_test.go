package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
)

// installFake creates a fake installed version of a distribution.
func installFake(t *testing.T, bindir, dist, version string) {
	t.Helper()
	dir := filepath.Join(bindir, "binaries", dist)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, version), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// Local must write every distribution/version pair it is given, including
// a new distribution that follows one already present in .binenv.lock.
func TestLocalMultiplePairsWithExistingEntry(t *testing.T) {
	bindir := t.TempDir()
	installFake(t, bindir, "alpha", "1.0.0")
	installFake(t, bindir, "beta", "2.0.0")

	work := t.TempDir()
	t.Chdir(work)
	if err := os.WriteFile(".binenv.lock", []byte("alpha=0.9.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := &App{bindir: bindir, logger: zerolog.Nop()}
	if err := a.Local("alpha", "1.0.0", "beta", "2.0.0"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(".binenv.lock")
	if err != nil {
		t.Fatal(err)
	}
	want := "alpha=1.0.0\nbeta=2.0.0\n"
	if string(got) != want {
		t.Fatalf(".binenv.lock = %q, want %q", got, want)
	}
}
