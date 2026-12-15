package n4kit

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func completion(args []string, s cli.Stdio) int {
	if len(args) != 1 || args[0] != "bash" {
		fmt.Fprintln(s.Err, "usage: n4kit completion bash   (bash is the only shell supported)")
		return 2
	}
	var words []string
	for _, v := range verbs {
		words = append(words, v.name)
	}
	words = append(words, "help", "exit-codes", "completion", "--shared-exit", "--help")
	fmt.Fprintf(s.Out, completionBash, strings.Join(words, " "), "bash", "exit-codes", "--markdown")
	return 0
}

// completionBash completes the verb as the first word (after an optional --shared-exit), the verb for help,
// and the options of exit-codes and completion. Usage: source <(n4kit completion bash)
const completionBash = `# bash completion for n4kit (source <(n4kit completion bash))
_n4kit() {
  local cur="${COMP_WORDS[COMP_CWORD]}" i=1
  [ "${COMP_WORDS[1]:-}" = "--shared-exit" ] && i=2
  if [ "$COMP_CWORD" -le "$i" ]; then
    COMPREPLY=($(compgen -W "%s" -- "$cur"))
    return
  fi
  case "${COMP_WORDS[$i]}" in
    help) COMPREPLY=($(compgen -W "$(n4kit --help 2>/dev/null | awk '/^  [a-z-]+ /{print $1}')" -- "$cur")) ;;
    completion) COMPREPLY=($(compgen -W "%s" -- "$cur")) ;;
    %s) COMPREPLY=($(compgen -W "%s" -- "$cur")) ;;
    *) COMPREPLY=($(compgen -f -- "$cur")) ;;
  esac
}
complete -F _n4kit n4kit
`
