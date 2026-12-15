package ngdeploy

import "strings"

// unchanged lists the jars of the mode when the station holds every one of them, byte for byte as the build
// made them (cmp -s): the copy replaces nothing then, and a backup of them is a copy of the state the last
// backup already holds. Writing it anyway pushes the pre-change backup out of the KEEP_N newest after a few
// repeats of one deploy. "" when any jar of the mode is missing, is not a regular file or differs.
func (d *deploy) unchanged() string {
	var names []string
	for _, profile := range profilesOf[d.raw[optMode]] {
		held := d.deployedJar(d.jarName(profile))
		if is, err := regular(held); err != nil || !is || !sameBytes(held, d.builtJar(profile)) {
			return ""
		}
		names = append(names, d.jarName(profile))
	}
	return strings.Join(names, " ")
}
