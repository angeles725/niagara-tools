package buildmodule

// The message of a gradle cache a killed build left locked or damaged (#1494; cachelock.go).
const (
	// msgCacheLocked takes the cache path gradle named and the gradle root.
	msgCacheLocked = "build.sh: gradle's cache is locked or damaged (a build that was killed mid-write left it; it is not this module): %[1]s\n" +
		"  1. from %[2]s: ./gradlew --stop   (ends a daemon that still holds the lock; check with ps that no gradle java is left)\n" +
		"  2. delete only the single lock or checksum file gradle named under that path, never the cache itself\n" +
		"  then re-run. docs/knowledge-base/wsl-build-gotchas.md Card 5"
)
