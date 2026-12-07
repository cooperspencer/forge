package store

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestClaimJobNoStarvationPast100(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "forge.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	u, err := st.CreateUser(ctx, "alice", true, false)
	if err != nil {
		t.Fatal(err)
	}
	r, err := st.CreateRepo(ctx, u.ID, "app", "", false, 0, "main")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := st.CreateRunner(ctx, "linux-1", []string{"linux"})
	if err != nil {
		t.Fatal(err)
	}
	rn, err := st.RunnerByToken(ctx, tok)
	if err != nil {
		t.Fatal(err)
	}

	// Queue 120 unmatchable jobs followed by 1 matchable job.
	jobs := make([]NewJob, 0, 121)
	for i := 0; i < 120; i++ {
		jobs = append(jobs, NewJob{
			Key:    fmt.Sprintf("gpu-%d", i),
			Name:   fmt.Sprintf("gpu-%d", i),
			Spec:   `{}`,
			Labels: []string{"gpu"},
		})
	}
	jobs = append(jobs, NewJob{
		Key:    "linux-job",
		Name:   "linux-job",
		Spec:   `{}`,
		Labels: []string{"linux"},
	})
	if _, err := st.CreateRun(ctx, &Run{RepoID: r.ID, Pipeline: "ci", Trigger: "push", Ref: "refs/heads/main", SHA: "deadbeef"}, u.ID, jobs); err != nil {
		t.Fatal(err)
	}

	claimed, err := st.ClaimJob(ctx, rn.ID, []string{"linux"})
	if err != nil {
		t.Fatalf("ClaimJob starved behind 120 unmatchable jobs: %v", err)
	}
	if claimed.Key != "linux-job" {
		t.Errorf("claimed = %q, want linux-job", claimed.Key)
	}
}
