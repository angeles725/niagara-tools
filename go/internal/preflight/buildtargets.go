package preflight

import (
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/modjar"
	"github.com/angeles725/niagara-tools/go/internal/niagaraversion"
)

// buildTargets checks the pairs written in .build-targets, in file order. Preflight has no --target:
// another block's mistake must not stop this build. Leave invalid files and missing overrides to build.sh.
func (r *run) buildTargets() {
	if r.win {
		return
	}
	path := filepath.Join(r.gr, buildstatefields.BuildTargetsFile)
	if !lint.IsFile(path) {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	blocks, err := buildstatefields.ParseBuildTargets(string(data))
	if err != nil {
		return
	}
	for _, block := range blocks {
		if block.Home == "" || block.Version == "" {
			continue
		}
		if mismatch := targetMismatch(block); mismatch != "" {
			r.row("WARN", "build-target", path+" ["+block.Name+"] records niagara_target "+block.Version+", but "+
				mismatch+" — correct niagara_home or niagara_target in this block")
		}
	}
}

// Like buildmodule.checkTargetHome, check the home first, then a mirror's source. Only a readable
// baja.jar can establish a mismatch; the directory name is not evidence of the installed version.
func targetMismatch(block buildstatefields.BuildTarget) string {
	if version := otherNiagaraLine(block.Home, block.Version); version != "" {
		return "niagara_home " + block.Home + " is Niagara " + version
	}
	if !modjar.IsMirror(block.Home) {
		return ""
	}
	source := modjar.MirrorSource(block.Home)
	if source == "" {
		return ""
	}
	if version := otherNiagaraLine(source, block.Version); version != "" {
		return "the installation " + source + " (the source of mirror " + block.Home + ") is Niagara " + version
	}
	return ""
}

// otherNiagaraLine returns the installed version only when its major.minor differs from target's.
func otherNiagaraLine(home, target string) string {
	installed, _, err := niagaraversion.InstallVersion(home)
	if err != nil {
		return ""
	}
	if match, err := niagaraversion.Match(target, installed); err == nil && !match {
		return installed
	}
	return ""
}
