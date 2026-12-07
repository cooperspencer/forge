package forge

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/cooperspencer/forge/internal/config"
	"github.com/cooperspencer/forge/internal/gitx"
	"github.com/cooperspencer/forge/internal/protect"
	"github.com/cooperspencer/forge/internal/store"
	"github.com/rs/zerolog"
)

func TestBranchProtectionReviewHardening(t *testing.T) {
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

	admin, _ := f.Store.CreateUser(ctx, "admin", true, false)
	writer, _ := f.Store.CreateUser(ctx, "bob", false, false)
	outsider, _ := f.Store.CreateUser(ctx, "eve", false, false)

	r, err := f.CreateRepo(ctx, admin, "admin", "pub", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Store.SetCollaborator(ctx, r.ID, writer.ID, "write"); err != nil {
		t.Fatal(err)
	}

	g := f.Git(r)
	sig := gitx.Signature{Name: "admin", Email: "admin@forge"}
	baseSHA, err := g.WriteFiles(ctx, "main", map[string][]byte{"a.txt": []byte("v1\n")}, "init", sig, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.UpdateRef(ctx, "refs/heads/feat", baseSHA, gitx.ZeroSHA); err != nil {
		t.Fatal(err)
	}
	shaA, err := g.WriteFiles(ctx, "feat", map[string][]byte{"a.txt": []byte("v2\n")}, "commit A", sig, baseSHA)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.SetProtection(ctx, admin, r, protect.Rule{
		Pattern:        "main",
		Push:           protect.PushNone,
		Approvals:      1,
		BlockOnChanges: true,
	}); err != nil {
		t.Fatal(err)
	}

	pr, err := f.OpenPR(ctx, admin, r, "main", r, "feat", "feature", "")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Read-only outsider cannot approve or request changes (can still comment).
	if err := f.Comment(ctx, outsider, r, pr, &store.Comment{Review: "approve", Body: "lgtm"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("outsider approve = %v, want ErrForbidden", err)
	}
	if err := f.Comment(ctx, outsider, r, pr, &store.Comment{Review: "changes", Body: "block"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("outsider changes = %v, want ErrForbidden", err)
	}
	if err := f.Comment(ctx, outsider, r, pr, &store.Comment{Body: "just a comment"}); err != nil {
		t.Errorf("outsider regular comment failed: %v", err)
	}

	// 2. Writer approves commit A, then author pushes commit B -> approval becomes stale.
	if err := f.Comment(ctx, writer, r, pr, &store.Comment{Review: "approve", Body: "ok for A"}); err != nil {
		t.Fatalf("writer approve: %v", err)
	}
	st, err := f.PRStatus(ctx, r, pr)
	if err != nil || len(st.Approvals) != 1 || st.Approvals[0] != "bob" {
		t.Fatalf("after approval of A: err=%v approvals=%v", err, st.Approvals)
	}

	shaB, err := g.WriteFiles(ctx, "feat", map[string][]byte{"a.txt": []byte("v3\n")}, "commit B", sig, shaA)
	if err != nil {
		t.Fatal(err)
	}
	f.syncPR(ctx, r, pr, r, shaB, admin.ID)
	pr, _ = f.Store.IssueByNumber(ctx, r.ID, pr.Number)

	if _, err := f.MergePR(ctx, admin, r, pr, "merge"); err == nil || !strings.Contains(err.Error(), "needs 1 approval(s), has 0") {
		t.Fatalf("stale approval allowed merge: %v", err)
	}

	// 3. Writer re-approves commit B -> counted once (no duplicate), then revoking collaborator drops approval.
	if err := f.Comment(ctx, writer, r, pr, &store.Comment{Review: "approve", Body: "ok for B"}); err != nil {
		t.Fatalf("writer re-approve: %v", err)
	}
	st, err = f.PRStatus(ctx, r, pr)
	if err != nil || len(st.Approvals) != 1 || st.Approvals[0] != "bob" {
		t.Fatalf("after re-approval of B: err=%v approvals=%v", err, st.Approvals)
	}
	if err := f.Store.RemoveCollaborator(ctx, r.ID, writer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.MergePR(ctx, admin, r, pr, "merge"); err == nil || !strings.Contains(err.Error(), "needs 1 approval(s), has 0") {
		t.Fatalf("revoked collaborator approval still counted: %v", err)
	}

	// Restore collaborator and verify fail-closed when PRStatus errors (missing head ref).
	if err := f.Store.SetCollaborator(ctx, r.ID, writer.ID, "write"); err != nil {
		t.Fatal(err)
	}
	if err := g.DeleteRef(ctx, "refs/pull/1/head"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.MergePR(ctx, admin, r, pr, "merge"); err == nil || !strings.Contains(err.Error(), "cannot verify branch protection") {
		t.Fatalf("MergePR should fail closed when PRStatus errors: %v", err)
	}
}
