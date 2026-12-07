package forge

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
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
