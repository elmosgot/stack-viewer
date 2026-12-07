package source

import (
	"sort"
	"strings"
)

// RemoteRef is one remote-tracking branch present in the local checkout.
type RemoteRef struct {
	Remote string // origin
	Name   string // feature/foo (without remote/)
	Ref    string // origin/feature/foo
}

// RemoteGroup is one remote with its tracking refs.
type RemoteGroup struct {
	Name string
	Base string // compare base (usually origin/main)
	Refs []RemoteRef
}

func listRemoteGroups(repo, root string) []RemoteGroup {
	out, err := gitOutput(repo, "for-each-ref", "--format=%(refname:short)", "refs/remotes")
	if err != nil {
		return nil
	}
	byRemote := map[string][]RemoteRef{}
	for _, short := range nonEmptyLines(out) {
		remote, name, ok := splitRemoteRef(short)
		if !ok {
			continue
		}
		byRemote[remote] = append(byRemote[remote], RemoteRef{
			Remote: remote, Name: name, Ref: short,
		})
	}
	if len(byRemote) == 0 {
		return nil
	}
	names := make([]string, 0, len(byRemote))
	for name := range byRemote {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i] == "origin" {
			return true
		}
		if names[j] == "origin" {
			return false
		}
		return names[i] < names[j]
	})
	groups := make([]RemoteGroup, 0, len(names))
	for _, name := range names {
		refs := byRemote[name]
		sort.Slice(refs, func(i, j int) bool { return refs[i].Name < refs[j].Name })
		groups = append(groups, RemoteGroup{
			Name: name,
			Base: remoteCompareBase(repo, name, root),
			Refs: refs,
		})
	}
	return groups
}

func remoteCompareBase(repo, remote, root string) string {
	if root != "" {
		candidate := remote + "/" + root
		if gitOK(repo, "rev-parse", "--verify", candidate) {
			return candidate
		}
	}
	return root
}

func splitRemoteRef(short string) (remote, name string, ok bool) {
	remote, name, cut := strings.Cut(short, "/")
	if !cut || remote == "" || name == "" {
		return "", "", false
	}
	// Skip symbolic remote HEAD (shown as just "origin" without slash — already
	// rejected above) and the "origin/HEAD" ref when present.
	if name == "HEAD" {
		return "", "", false
	}
	return remote, name, true
}

// RemoteBranchEntry compares a remote-tracking ref against the remote group's base.
func RemoteBranchEntry(ref RemoteRef, base string) Entry {
	return Entry{
		Kind: KindBranch, ID: ref.Ref, Label: ref.Ref,
		Base: base, Available: true,
	}
}
