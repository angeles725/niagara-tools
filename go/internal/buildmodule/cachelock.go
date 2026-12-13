package buildmodule

// sayCacheLocked explains a gradle cache that a killed build left locked or damaged (#1494): the path the
// message names (else the cache directory of the gradle user home), then the two commands of the recovery.
// The kit never deletes anything in the cache itself.
func (b *build) sayCacheLocked(log string) {
	path := logCachePath.FindString(log)
	if path == "" {
		path = b.gradleUserHome() + "/caches"
	}
	b.warn(msgCacheLocked, path, b.gradleRoot)
}
