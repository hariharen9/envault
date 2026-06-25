package hooks

import "fmt"

// ShellInit generates shell integration code for the given shell.
func ShellInit(shell string) (string, error) {
	switch shell {
	case "zsh":
		return zshInit(), nil
	case "bash":
		return bashInit(), nil
	case "fish":
		return fishInit(), nil
	default:
		return "", fmt.Errorf("unsupported shell: %s (supported: zsh, bash, fish)", shell)
	}
}

func zshInit() string {
	return `# envault shell integration
# Add to ~/.zshrc: eval "$(envault shell-init zsh)"
_envault_cd() {
    builtin cd "$@" || return
    if [ -f .envault ]; then
        envault status --quiet 2>/dev/null
    fi
}
alias cd='_envault_cd'
`
}

func bashInit() string {
	return `# envault shell integration
# Add to ~/.bashrc: eval "$(envault shell-init bash)"
_envault_cd() {
    builtin cd "$@" || return
    if [ -f .envault ]; then
        envault status --quiet 2>/dev/null
    fi
}
alias cd='_envault_cd'
`
}

func fishInit() string {
	return `# envault shell integration
# Add to ~/.config/fish/config.fish: envault shell-init fish | source
function cd --wraps='builtin cd'
    builtin cd $argv
    if test -f .envault
        envault status --quiet 2>/dev/null
    end
end
`
}
