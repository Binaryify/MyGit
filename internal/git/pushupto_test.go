package git

import (
	"context"
	"testing"
)

// TestPushUpTo checks that a push up to a commit sends it and those before
// it, leaving the later ones to push, to the upstream's branch even under
// another name, and that a branch with no upstream gets the remote's (#63).
func TestPushUpTo(t *testing.T) {
	r := repo(t)
	ctx := context.Background()
	commit := func(text string) {
		write(t, r, "a.txt", text+"\n")
		_ = r.Stage(ctx, "a.txt")
		_ = r.Commit(ctx, text, false)
	}
	commit("first")
	dir := t.TempDir()
	if _, err := git(ctx, Local, dir, "", nil, "init", "-q", "--bare"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Git(ctx, "remote", "add", "origin", dir); err != nil {
		t.Fatal(err)
	}
	commit("second")
	commit("third")
	st, _ := r.Status(ctx)
	out, _ := r.Outgoing(ctx, st)
	if len(out) != 3 {
		t.Fatalf("outgoing before %d", len(out))
	}

	// No upstream: the commits up to the second go, and origin becomes it.
	if err := r.PushUpTo(ctx, st, "origin", out[1].Hash, false); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if st.Upstream != "origin/"+st.Branch || st.Ahead != 1 {
		t.Fatalf("upstream %q, ahead %d", st.Upstream, st.Ahead)
	}
	if out, _ := r.Outgoing(ctx, st); len(out) != 1 || out[0].Subject != "third" {
		t.Fatalf("left %+v", out)
	}

	// Tracking a branch named otherwise: the push goes there.
	if _, err := r.Git(ctx, "checkout", "-q", "-b", "topic"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Git(ctx, "branch", "-q", "--set-upstream-to=origin/"+st.Branch); err != nil {
		t.Fatal(err)
	}
	commit("fourth")
	st, _ = r.Status(ctx)
	out, _ = r.Outgoing(ctx, st)
	if len(out) != 2 {
		t.Fatalf("outgoing on topic %d", len(out))
	}
	if err := r.PushUpTo(ctx, st, "origin", out[1].Hash, false); err != nil {
		t.Fatal(err)
	}
	st, _ = r.Status(ctx)
	if st.Ahead != 1 {
		t.Fatalf("ahead on topic %d", st.Ahead)
	}
	if _, err := r.Git(ctx, "rev-parse", "--verify", "-q", "refs/remotes/origin/topic"); err == nil {
		t.Fatal("pushed under the local name")
	}
}
