package ngdeploy

import "strings"

// gradleArgs are the arguments of every gradlew call: the three properties and those of --gradle-prop, then
// the tasks, then --no-daemon for a mirror build (isolate.go).
func (d *deploy) gradleArgs(tasks []string) []string {
	args := append([]string{
		"-Pniagara_home=" + d.niagaraHome,
		"-Pniagara_user_home=" + d.env("NIAGARA_USER_HOME"),
		"-Porg.gradle.java.installations.paths=" + d.env("JAVA_HOME"),
	}, d.gradleProps...)
	return append(append(args, tasks...), d.isolation...)
}

// build runs gradlew clean and jar for the profiles of the mode; a gradlew that fails is exit 30.
// --no-deploy ends the run here with the jars in build/libs, after the backup (backup.go).
func (d *deploy) build() int {
	mode := d.raw[optMode]
	var tasks []string
	for _, verb := range buildVerbs {
		for _, profile := range profilesOf[mode] {
			tasks = append(tasks, ":"+d.module+"-"+profile+":"+verb)
		}
	}
	d.say(msgBuild, mode, strings.Join(tasks, " "))
	status := d.show(d.env("GRADLEW_PATH"), d.gradleArgs(tasks)...)
	d.noteBuilt()
	if status != 0 {
		return d.fail(ExitBuild, msgBuildFailed)
	}
	d.say(msgBuildOK)
	if d.isOn(optNoDeploy) {
		if code := d.backup(); code != proceed {
			return code
		}
		d.say(msgNoDeploy)
		return ExitOK
	}
	return proceed
}
