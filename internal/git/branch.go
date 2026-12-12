package git

import (
	"context"
	"errors"
	"strconv"
	"strings"

	loc "mygit/locales"
)

// Branches are the local branches, by name.
func (r *Repo) Branches(ctx context.Context) ([]string, error) {
	out, err := r.Git(ctx, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// Switch checks a local branch out.
func (r *Repo) Switch(ctx context.Context, branch string) error {
	_, err := r.Git(ctx, "switch", branch)
	return err
}

// Fetch updates every remote's branches.
func (r *Repo) Fetch(ctx context.Context) error {
	_, err := r.Git(ctx, "fetch", "--all", "--prune")
	return err
}

// PullMode is how a pull joins the upstream's commits.
type PullMode string

const (
	PullFastForward PullMode = "--ff-only"   // only when no merge is needed
	PullRebase      PullMode = "--rebase"    // replay the branch's commits on them
	PullMerge       PullMode = "--no-rebase" // merge them
	PullConfigured  PullMode = ""            // as git is set to, pull.rebase
)

// Pull brings the upstream's commits in, stashing the changes not
// committed meanwhile, as IntelliJ does. A git before 2.27 stashes only
// with a rebase, and pulls otherwise as it can.
func (r *Repo) Pull(ctx context.Context, mode PullMode) error {
	args := []string{"pull"}
	if mode != PullConfigured {
		args = append(args, string(mode))
	}
	_, err := r.Git(ctx, append(args, "--autostash")...)
	if err != nil && strings.Contains(err.Error(), "autostash") {
		_, err = r.Git(ctx, args...)
	}
	return err
}

// Tips are where HEAD, its upstream and the refs also named point: a pull,
// a merge or a push that had nothing to do leaves them as they were.
func (r *Repo) Tips(ctx context.Context, also ...string) string {
	out, _ := r.Git(ctx, append([]string{"rev-parse", "HEAD", "@{upstream}"}, also...)...)
	return out
}

// Push sends the branch to its upstream, or to origin under its own name,
// which becomes its upstream, when it has none. Forced, it overwrites the
// remote's branch, if it is still where it was last fetched.
func (r *Repo) Push(ctx context.Context, st Status, force bool) error {
	if st.Upstream == "" && st.Branch != "" {
		return r.PushTo(ctx, st, "origin", force)
	}
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	_, err := r.Git(ctx, args...)
	return err
}

// PushTo sends the branch to a remote under its own name, as Push does,
// leaving its upstream as it is: the remote becomes it only when it has
// none (#56).
func (r *Repo) PushTo(ctx context.Context, st Status, remote string, force bool) error {
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	if st.Upstream == "" {
		args = append(args, "-u")
	}
	_, err := r.Git(ctx, append(args, remote, st.Branch)...)
	return err
}

// PushUpTo sends the branch's commits up to one of them to a remote, the
// later ones staying here (#63): to the upstream's branch when the remote
// is the upstream's, else under the branch's own name, which then becomes
// its upstream when it has none, as Push and PushTo do.
func (r *Repo) PushUpTo(ctx context.Context, st Status, remote, hash string, force bool) error {
	dst := "refs/heads/" + st.Branch
	if strings.HasPrefix(st.Upstream, remote+"/") {
		if out, err := r.Git(ctx, "config", "branch."+st.Branch+".merge"); err == nil && strings.TrimSpace(out) != "" {
			dst = strings.TrimSpace(out)
		}
	}
	args := []string{"push"}
	if force {
		args = append(args, "--force-with-lease")
	}
	if _, err := r.Git(ctx, append(args, remote, hash+":"+dst)...); err != nil {
		return err
	}
	if st.Upstream != "" {
		return nil
	}
	_, err := r.Git(ctx, "branch", "--set-upstream-to="+remote+"/"+st.Branch, st.Branch)
	return err
}

// Tags are the tags, by name, the newest first.
func (r *Repo) Tags(ctx context.Context) ([]string, error) {
	out, err := r.Git(ctx, "for-each-ref", "--sort=-creatordate", "--format=%(refname:short)", "refs/tags")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// PushTag sends one tag to origin.
func (r *Repo) PushTag(ctx context.Context, name string) error {
	_, err := r.Git(ctx, "push", "origin", "refs/tags/"+name)
	return err
}

// PushTags sends every tag to a remote.
func (r *Repo) PushTags(ctx context.Context, remote string) error {
	_, err := r.Git(ctx, "push", remote, "--tags")
	return err
}

// Refs sums up where HEAD and every ref point, to tell when the history
// changed.
func (r *Repo) Refs(ctx context.Context) string {
	out, _ := r.Git(ctx, "show-ref", "--head")
	return out
}

// RemoteBranches are the remotes' branches, "origin/main", without the
// remotes' HEADs.
func (r *Repo) RemoteBranches(ctx context.Context) ([]string, error) {
	out, err := r.Git(ctx, "for-each-ref", "--format=%(refname:short)", "refs/remotes")
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, b := range strings.Fields(out) {
		if !strings.HasSuffix(b, "/HEAD") && strings.Contains(b, "/") {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// CreateBranch makes a branch at start, HEAD when empty, and checks it out
// when asked.
func (r *Repo) CreateBranch(ctx context.Context, name, start string, checkout bool) error {
	args := []string{"branch", name}
	if checkout {
		args = []string{"switch", "-c", name}
	}
	if start != "" {
		args = append(args, start)
	}
	_, err := r.Git(ctx, args...)
	return err
}

// CheckoutRemote checks a remote's branch out as a local branch of its
// name, which tracks it.
func (r *Repo) CheckoutRemote(ctx context.Context, remoteBranch string) error {
	_, err := r.Git(ctx, "switch", "--track", remoteBranch)
	return err
}

// DeleteBranch deletes a local branch; without force, only one merged.
func (r *Repo) DeleteBranch(ctx context.Context, name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.Git(ctx, "branch", flag, name)
	return err
}

// BranchHash is the commit a local branch is at, empty when there is no
// such branch. A branch deleted is brought back at it, as it names the tip
// no other name may, and git keeps that commit until it prunes it.
func (r *Repo) BranchHash(ctx context.Context, name string) (string, error) {
	out, err := r.Git(ctx, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// UntrackedInTheWay are the untracked files a pull, a merge or a checkout
// failed not to overwrite with files of the same paths it brings.
func UntrackedInTheWay(err error) []string {
	if err == nil {
		return nil
	}
	_, list, ok := strings.Cut(err.Error(), "untracked working tree files would be overwritten by")
	if !ok {
		return nil
	}
	var paths []string
	for _, line := range strings.Split(list, "\n")[1:] {
		if !strings.HasPrefix(line, "\t") {
			break
		}
		path := strings.TrimPrefix(line, "\t")
		if p, err := strconv.Unquote(path); err == nil { // git quotes unusual paths, C's way
			path = p
		}
		paths = append(paths, path)
	}
	return paths
}

// NotMerged tells whether DeleteBranch failed for a branch not merged.
func NotMerged(err error) bool {
	return err != nil && strings.Contains(err.Error(), "not fully merged")
}

// DeleteRemoteBranch deletes "origin/name" on its remote.
func (r *Repo) DeleteRemoteBranch(ctx context.Context, remoteBranch string) error {
	remote, name, _ := strings.Cut(remoteBranch, "/")
	_, err := r.Git(ctx, "push", remote, "--delete", name)
	return err
}

// RenameBranch renames a local branch.
func (r *Repo) RenameBranch(ctx context.Context, from, to string) error {
	_, err := r.Git(ctx, "branch", "-m", from, to)
	return err
}

// ValidBranchName tells whether git takes name for a branch.
func (r *Repo) ValidBranchName(ctx context.Context, name string) bool {
	_, err := r.Git(ctx, "check-ref-format", "--branch", name)
	return err == nil && name != ""
}

// UpdateBranch brings a branch not checked out up to its upstream without
// switching to it (#45): it fetches the upstream's branch into it, which
// git does only as a fast-forward.
func (r *Repo) UpdateBranch(ctx context.Context, branch string) error {
	remote := r.config(ctx, "", "branch."+branch+".remote")
	merge := r.config(ctx, "", "branch."+branch+".merge")
	if remote == "" || merge == "" {
		return errors.New(loc.ErrNoUpstream(branch))
	}
	_, err := r.Git(ctx, "fetch", remote, merge+":refs/heads/"+branch)
	if err != nil && (strings.Contains(err.Error(), "non-fast-forward") || strings.Contains(err.Error(), "rejected")) {
		return errors.New(loc.ErrUpdateDiverged(branch))
	}
	return err
}
