package gitx

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBlobBoundedAndStreamBlob(t *testing.T) {
	ctx := context.Background()
	bare := filepath.Join(t.TempDir(), "repo.git")
	r, err := Init(ctx, bare, "main")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = work
		c.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	payload := bytes.Repeat([]byte("abcdefghij"), 1024) // 10 KiB
	if err := os.WriteFile(filepath.Join(work, "big.bin"), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(work, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "sub", "empty.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "init")
	run("push", "-q", bare, "main")

	// Bounded Blob read truncates cleanly at max bytes.
	got, trunc, err := r.Blob(ctx, "main", "big.bin", 128)
	if err != nil {
		t.Fatalf("Blob(128): %v", err)
	}
	if !trunc || len(got) != 128 || !bytes.Equal(got, payload[:128]) {
		t.Errorf("Blob(128): trunc=%v len=%d", trunc, len(got))
	}

	// Exact size is not marked truncated.
	got, trunc, err = r.Blob(ctx, "main", "big.bin", int64(len(payload)))
	if err != nil || trunc || !bytes.Equal(got, payload) {
		t.Errorf("Blob(exact): err=%v trunc=%v len=%d", err, trunc, len(got))
	}

	// Missing file returns ErrNotFound.
	if _, _, err := r.Blob(ctx, "main", "missing.txt", 64); !errors.Is(err, ErrNotFound) {
		t.Errorf("Blob(missing) = %v, want ErrNotFound", err)
	}

	// StreamBlob streams full content without buffering.
	var buf bytes.Buffer
	if err := r.StreamBlob(ctx, "main", "big.bin", &buf); err != nil {
		t.Fatalf("StreamBlob(big.bin): %v", err)
	}
	if !bytes.Equal(buf.Bytes(), payload) {
		t.Errorf("StreamBlob mismatch: got %d bytes", buf.Len())
	}

	// StreamBlob on directory (tree) or missing file returns ErrNotFound without writing.
	buf.Reset()
	if err := r.StreamBlob(ctx, "main", "sub", &buf); !errors.Is(err, ErrNotFound) || buf.Len() != 0 {
		t.Errorf("StreamBlob(dir) = %v (wrote %d), want ErrNotFound", err, buf.Len())
	}
	if err := r.StreamBlob(ctx, "main", "nope", &buf); !errors.Is(err, ErrNotFound) || buf.Len() != 0 {
		t.Errorf("StreamBlob(missing) = %v (wrote %d), want ErrNotFound", err, buf.Len())
	}

	// Negative skip is clamped to 0 and invalid path chars are rejected.
	if cs, err := r.Log(ctx, "main", -5, 10, ""); err != nil || len(cs) != 1 {
		t.Errorf("Log(skip=-5) = %d, %v; want 1 commit", len(cs), err)
	}
	if _, err := r.Tree(ctx, "main", "bad\npath"); !errors.Is(err, ErrBadArg) {
		t.Errorf("Tree(control char) = %v, want ErrBadArg", err)
	}
	if _, _, err := r.Blob(ctx, "main", "bad\x00path", 10); !errors.Is(err, ErrBadArg) {
		t.Errorf("Blob(control char) = %v, want ErrBadArg", err)
	}
}

func TestCleanEnvStripsSecrets(t *testing.T) {
	t.Setenv("FORGE_SECRET_KEY", "master-secret")
	t.Setenv("FORGE_RUNNER_TOKEN", "fgr_secret")
	t.Setenv("SAFE_KEEP_VAR", "ok")
	for _, kv := range CleanEnv() {
		if kv == "FORGE_SECRET_KEY=master-secret" || kv == "FORGE_RUNNER_TOKEN=fgr_secret" {
			t.Errorf("CleanEnv leaked %q", kv)
		}
	}
}
