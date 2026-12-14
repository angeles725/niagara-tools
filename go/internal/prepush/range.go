package prepush

// pushedRange is the commit range a ref line pushes. An existing remote ref is gated from the remote
// sha. A new remote ref is gated from where the branch left main: diffing the lone local sha would
// compare it with the working tree (empty after a clean commit) and pass every new branch unchecked.
// ok is false after the refusal is printed.
func (h hook) pushedRange(localSha, remoteSha string) (rng string, ok bool) {
	if !isNewRemoteRef(remoteSha) {
		return remoteSha + ".." + localSha, true
	}
	for _, mainRef := range newBranchBases {
		if base, found := gitOut(nil, "merge-base", mainRef, localSha); found {
			if base == "" {
				break
			}
			return base + ".." + localSha, true
		}
	}
	refuse(h.s.Err, msgNoBase, localSha)
	return "", false
}

// branchRange is the range the changelog gate reads: the whole branch, from its merge base with the first
// of newBranchBases that exists to the pushed commit, like ci.yml's origin/main..HEAD. The pushed range is
// the remote→local delta, which on a force-push holds a rewritten commit without the fragment an earlier
// commit of the branch carries. Without a base the pushed range stands. [ev: issue #1532]
func branchRange(pushed, localSha string) string {
	for _, mainRef := range newBranchBases {
		if base, found := gitOut(nil, "merge-base", mainRef, localSha); found && base != "" {
			return base + ".." + localSha
		}
	}
	return pushed
}
