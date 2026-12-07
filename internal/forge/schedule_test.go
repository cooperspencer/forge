package forge

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/cooperspencer/forge/internal/config"
	"github.com/cooperspencer/forge/internal/gitx"
	"github.com/cooperspencer/forge/internal/store"
	"github.com/rs/zerolog"
)

func TestRunSchedulesSkipsPullMirrorWithoutRunCI(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	ctx := context.Background()
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	f, err := New(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	admin, err := f.Store.CreateUser(ctx, "admin", true, false)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.CreateRepo(ctx, admin, "admin", "upstream-mirror", "", false)
	if err != nil {
		t.Fatal(err)
	}
	pipe := []byte("name: every-min\non:\n  schedule:\n    - \"* * * * *\"\njobs:\n  t:\n    image: alpine:3\n    steps: [\"echo hi\"]\n")
	if _, err := f.Git(r).WriteFiles(ctx, r.DefaultBranch, map[string][]byte{".forge.yml": pipe}, "add schedule", gitx.Signature{Name: "admin", Email: "admin@forge"}, ""); err != nil {
		t.Fatal(err)
	}

	// Mark repo as a pull mirror with RunCI=false (the default).
	m := &store.Mirror{RepoID: r.ID, Direction: MirrorPull, URL: "https://example.com/org/repo.git", Interval: DefaultMirrorInterval, RunCI: false}
	if err := f.Store.CreateMirror(ctx, m); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	if n, err := f.RunSchedules(ctx, now); err != nil || n != 0 {
		t.Fatalf("pull mirror with run_ci=false: got %d runs, err=%v; want 0", n, err)
	}
	if runs, _ := f.Store.Runs(ctx, r.ID, 10); len(runs) != 0 {
		t.Fatalf("expected no runs for pull mirror with run_ci=false, got %d", len(runs))
	}

	// Enabling RunCI on the pull mirror allows its scheduled pipelines to run.
	m.RunCI = true
	if err := f.Store.UpdateMirror(ctx, m); err != nil {
		t.Fatal(err)
	}
	if n, err := f.RunSchedules(ctx, now); err != nil || n != 1 {
		t.Fatalf("pull mirror with run_ci=true: got %d runs, err=%v; want 1", n, err)
	}

	// Turning RunCI back off stops future scheduled runs and evicts the cache.
	m.RunCI = false
	if err := f.Store.UpdateMirror(ctx, m); err != nil {
		t.Fatal(err)
	}
	if n, err := f.RunSchedules(ctx, now.Add(time.Minute)); err != nil || n != 0 {
		t.Fatalf("pull mirror after disabling run_ci: got %d runs, err=%v; want 0", n, err)
	}
}
