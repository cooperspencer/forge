package forge

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/cooperspencer/forge/internal/store"
	gossh "golang.org/x/crypto/ssh"
)

func genPubKey(t *testing.T) gossh.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pk, err := gossh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return pk
}

func TestRegisterAtomicFirstUserAdmin(t *testing.T) {
	t.Run("closed registration allows only one first admin under concurrency", func(t *testing.T) {
		f := newTestMirrorForge(t)
		f.Cfg.AllowRegistration = false
		ctx := context.Background()

		const workers = 8
		keys := make([]gossh.PublicKey, workers)
		for i := range keys {
			keys[i] = genPubKey(t)
		}
		var wg sync.WaitGroup
		results := make(chan *store.User, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				u, err := f.Register(ctx, fmt.Sprintf("user%d", i), keys[i])
				if err == nil {
					results <- u
				}
			}(i)
		}
		wg.Wait()
		close(results)

		var created []*store.User
		for u := range results {
			created = append(created, u)
		}
		if len(created) != 1 || !created[0].IsAdmin {
			t.Fatalf("expected exactly 1 admin user, got %d (%+v)", len(created), created)
		}
	})

	t.Run("open registration grants admin to exactly one first user under concurrency", func(t *testing.T) {
		f := newTestMirrorForge(t)
		f.Cfg.AllowRegistration = true
		ctx := context.Background()

		const workers = 8
		keys := make([]gossh.PublicKey, workers)
		for i := range keys {
			keys[i] = genPubKey(t)
		}
		var wg sync.WaitGroup
		results := make(chan *store.User, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				u, err := f.Register(ctx, fmt.Sprintf("user%d", i), keys[i])
				if err == nil {
					results <- u
				}
			}(i)
		}
		wg.Wait()
		close(results)

		admins, total := 0, 0
		for u := range results {
			total++
			if u.IsAdmin {
				admins++
			}
		}
		if total != workers || admins != 1 {
			t.Fatalf("got total=%d admins=%d, want total=%d admins=1", total, admins, workers)
		}
	})
}

func TestDeleteUserWithIssuesCommentsReleasesAndMergedPR(t *testing.T) {
	f := newTestMirrorForge(t)
	ctx := context.Background()

	alice, err := f.Store.CreateUser(ctx, "alice", true, false)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := f.Store.CreateUser(ctx, "bob", false, false)
	if err != nil {
		t.Fatal(err)
	}

	aliceRepo, err := f.CreateRepo(ctx, alice, "alice", "app", "", false)
	if err != nil {
		t.Fatal(err)
	}
	bobRepo, err := f.CreateRepo(ctx, bob, "bob", "personal", "", false)
	if err != nil {
		t.Fatal(err)
	}
	bobRepoPath := f.RepoPath(bobRepo)
	if err := f.Store.SetCollaborator(ctx, aliceRepo.ID, bob.ID, "write"); err != nil {
		t.Fatal(err)
	}

	// Bob authors an issue, a comment, a release, and merges a PR on alice/app.
	iss, err := f.CreateIssue(ctx, bob, aliceRepo, "bug report", "details")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Comment(ctx, bob, aliceRepo, iss, &store.Comment{Body: "more info"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.CreateRelease(ctx, aliceRepo.ID, bob.ID, "v1.0", "Release 1.0", "notes"); err != nil {
		t.Fatal(err)
	}
	pr, err := f.Store.CreatePullRequest(ctx, aliceRepo.ID, alice.ID, "my pr", "", store.PullRequest{
		HeadRepoID: aliceRepo.ID, HeadBranch: "feat", BaseBranch: "main", HeadSHA: "deadbeef",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Store.MarkMerged(ctx, pr.ID, bob.ID, "cafebabe"); err != nil {
		t.Fatal(err)
	}

	// Non-admin and self-delete are rejected.
	if err := f.DeleteUser(ctx, bob, alice); err != ErrForbidden {
		t.Errorf("non-admin DeleteUser = %v, want ErrForbidden", err)
	}
	if err := f.DeleteUser(ctx, alice, alice); err == nil {
		t.Error("admin deleted themselves")
	}

	// Deleting bob succeeds cleanly despite all FK references in alice/app.
	if err := f.DeleteUser(ctx, alice, bob); err != nil {
		t.Fatalf("DeleteUser(bob) failed: %v", err)
	}
	if _, err := f.Store.UserByID(ctx, bob.ID); err != store.ErrNotFound {
		t.Errorf("bob still exists: %v", err)
	}
	if _, err := os.Stat(bobRepoPath); !os.IsNotExist(err) {
		t.Errorf("bob's repo directory still exists on disk: %v", err)
	}

	// Alice's issue, comment, release, and merged PR remain intact and readable.
	gotIss, err := f.Store.IssueByNumber(ctx, aliceRepo.ID, iss.Number)
	if err != nil || gotIss.Author != "deleted" || gotIss.AuthorID != 0 {
		t.Errorf("issue after delete = %+v, %v", gotIss, err)
	}
	cs, err := f.Store.Comments(ctx, iss.ID)
	if err != nil || len(cs) != 1 || cs[0].Author != "deleted" || cs[0].AuthorID != 0 {
		t.Errorf("comments after delete = %+v, %v", cs, err)
	}
	rels, err := f.Store.Releases(ctx, aliceRepo.ID)
	if err != nil || len(rels) != 1 || rels[0].Author != "deleted" {
		t.Errorf("releases after delete = %+v, %v", rels, err)
	}
	gotPR, err := f.Store.IssueByNumber(ctx, aliceRepo.ID, pr.Number)
	if err != nil || gotPR.PR == nil || gotPR.PR.MergedBy != "" {
		t.Errorf("merged PR after delete = %+v, %v", gotPR, err)
	}
}
