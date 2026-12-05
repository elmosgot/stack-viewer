package source

import "strings"

// resolveMergedPREnds returns the main tip at merge (first parent) and a
// fallback head. ok is false when the PR has no usable merge commit locally.
func resolveMergedPREnds(repo string, payload prViewPayload) (base, head string, ok bool) {
	if payload.MergeCommit == nil {
		return "", "", false
	}
	oid := strings.TrimSpace(payload.MergeCommit.Oid)
	if oid == "" {
		return "", "", false
	}
	parents, err := mergeCommitParents(repo, oid)
	if err != nil || len(parents) == 0 {
		return "", "", false
	}
	base = parents[0]
	switch len(parents) {
	case 1:
		// Squash/rebase merge: compare against the merge commit itself.
		head = oid
	default:
		head = parents[1]
	}
	return base, head, true
}

func mergeCommitParents(repo, oid string) ([]string, error) {
	out, err := gitOutput(repo, "rev-list", "--parents", "-n", "1", oid)
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) < 2 {
		return nil, nil
	}
	// fields[0] is the commit itself; the rest are parents.
	return fields[1:], nil
}

// pickMergedHead prefers the PR head OID when present, else the merge fallback.
func pickMergedHead(headRefOid, mergeFallback string) string {
	if h := strings.TrimSpace(headRefOid); h != "" {
		return h
	}
	return strings.TrimSpace(mergeFallback)
}
