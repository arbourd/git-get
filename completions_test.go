package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestShellCompletion(t *testing.T) {
	const prefix = "github.com/arbourd/"
	const repository = prefix + "git-get"
	cases := []struct {
		name, line, shell string
		want, reject      []string
	}{
		{name: "host", line: "git-get githu", want: []string{"github.com/"}},
		{name: "host via git get", line: "git get githu", want: []string{"github.com/"}},
		{name: "owner via git get", line: "git get github.com/arb", want: []string{prefix}},
		{name: "repository", line: "git-get " + prefix, want: []string{repository}},
		{name: "repository via git -C", line: "git -C . get " + prefix, want: []string{repository}},
		{name: "nothing after dash-prefixed repository", line: "git-get -- -repo " + prefix, reject: []string{repository}},
		{name: "repository after -v", line: "git-get -v " + prefix, want: []string{repository}},
		{name: "nothing after repository", line: "git-get " + repository + " " + prefix, reject: []string{repository}},
		{name: "flags", line: "git-get --v", want: []string{"--verbose", "--version"}},
		{name: "repository via git get", line: "git get -v " + prefix, want: []string{repository}},
		{name: "nothing after repository via git get", line: "git get " + repository + " " + prefix, reject: []string{repository}},
		{name: "nothing after -v and repository via git get", line: "git get -v " + repository + " " + prefix, reject: []string{repository}},
		{name: "flags via git get", line: "git get --v", want: []string{"--verbose", "--version"}},
		{name: "repository after --verbose via git get", line: "git get --verbose " + prefix, want: []string{repository}},
		{name: "nothing after repository via git.exe", line: "git.exe get " + repository + " " + prefix, shell: "pwsh", reject: []string{repository}},
	}

	zshSetup := completionEnv(t)

	shells := []string{"bash", "fish", "zsh", "pwsh"}
	if runtime.GOOS == "windows" {
		shells = []string{"pwsh"}
	}
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Fatalf("completion tests require %s: %v", shell, err)
			}
			for _, tc := range cases {
				if tc.shell != "" && tc.shell != shell {
					continue
				}
				t.Run(tc.name, func(t *testing.T) {
					got := shellCompletion(t, shell, tc.line, zshSetup)
					for _, candidate := range tc.want {
						if !got[candidate] {
							t.Errorf("missing %q in %v", candidate, got)
						}
					}
					for _, candidate := range tc.reject {
						if got[candidate] {
							t.Errorf("unexpected %q in %v", candidate, got)
						}
					}
				})
			}
		})
	}
}

func completionEnv(t *testing.T) string {
	t.Helper()
	gitConfigGlobalFixture(t)
	binDir := t.TempDir()
	bin := filepath.Join(binDir, "git-get")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build git-get: %v\n%s", err, out)
	}
	setupGetpath(t)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	setup := filepath.Join(home, "zsh-setup")
	if err := os.WriteFile(setup, []byte(zshCompletionSetup), 0600); err != nil {
		t.Fatal(err)
	}
	return setup
}

func shellCompletion(t *testing.T, shell, line, zshSetup string) map[string]bool {
	t.Helper()
	args := map[string][]string{
		"bash": {"--noprofile", "--norc", "-c", bashCompletion, "bash"},
		"fish": {"--no-config", "-c", fishCompletion},
		"zsh":  {"-dfc", zshCompletion},
		"pwsh": {"-NoProfile", "-NonInteractive", "-Command", powerShellCompletion},
	}
	shellArgs := args[shell]
	if shell == "bash" {
		shellArgs = append(shellArgs, strings.Fields(line)...)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, shellArgs...)
	cmd.Env = append(cmd.Environ(),
		"COMPLETION_LINE="+line, "BASH_ENV=", "TERM=dumb",
		"COMPLETION_SCRIPT=completions/git-get.zsh",
		"COMPLETION_SETUP="+zshSetup,
		"COMPLETION_OUTPUT="+filepath.Join(t.TempDir(), "zsh-candidates"),
	)
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			t.Fatalf("%s: %v\n%s", shell, err, exit.Stderr)
		}
		t.Fatalf("%s: %v", shell, err)
	}

	candidates := make(map[string]bool)
	for outputLine := range strings.Lines(string(out)) {
		candidate, _, _ := strings.Cut(strings.TrimSpace(outputLine), "\t")
		if candidate != "" {
			candidates[candidate] = true
		}
	}
	return candidates
}

const bashCompletion = `source completions/git-get.bash || exit
COMP_WORDS=("$@")
COMP_CWORD=$((${#COMP_WORDS[@]} - 1))
if [[ ${COMP_WORDS[0]} == git ]]; then
    words=("${COMP_WORDS[@]}")
    cword=$COMP_CWORD
    __git_cmd_idx=1
    if [[ ${words[1]} == -C ]]; then
        __git_cmd_idx=3
    fi
fi
_git_get
printf '%s\n' "${COMPREPLY[@]}"`

const fishCompletion = `source completions/git-get.fish
complete --do-complete "$COMPLETION_LINE"`

// Use the same completion widgets as an interactive Zsh session.
const zshCompletion = `zmodload zsh/zpty
zpty -b completion zsh -df
zpty -w completion 'source "$COMPLETION_SETUP"'
for marker in __completion_ready__ __completion_done__; do
    for (( attempt=0; attempt<250; attempt++ )); do
        if [[ -f $COMPLETION_OUTPUT && $(< "$COMPLETION_OUTPUT") == *$marker* ]]; then
            break
        fi
        while zpty -r completion ignored; do :; done
        sleep .02
    done
    (( attempt<250 )) || exit 1
    if [[ $marker == __completion_ready__ ]]; then
        zpty -w -n completion $'\x18'
    fi
done
while IFS= read -r candidate; do
    [[ $candidate == __completion_* ]] || print -r -- "$candidate"
done < "$COMPLETION_OUTPUT"`

const zshCompletionSetup = `
autoload -Uz compinit
# Ignore insecure completion paths so compinit cannot prompt in CI.
compinit -D -i
source "$COMPLETION_SCRIPT"
compadd() {
    local -a matches
    if (( ${argv[(I)-[AOD]]} )); then
        builtin compadd "$@"
    else
        builtin compadd -A matches "$@"
        if (( ${#matches} )); then
            print -rl -- "${matches[@]}" >> "$COMPLETION_OUTPUT"
        fi
        builtin compadd "$@"
    fi
}
completion_probe() {
    BUFFER=$COMPLETION_LINE
    CURSOR=${#BUFFER}
    zle list-choices
    print -r -- __completion_done__ >> "$COMPLETION_OUTPUT"
    BUFFER=
}
zle -N completion_probe
bindkey "^X" completion_probe
print -r -- __completion_ready__ >> "$COMPLETION_OUTPUT"
`

const powerShellCompletion = `$ErrorActionPreference = 'Stop'
. ./completions/git-get.ps1
$line = $env:COMPLETION_LINE
(TabExpansion2 -inputScript $line -cursorColumn $line.Length).CompletionMatches | ForEach-Object { $_.CompletionText }`
