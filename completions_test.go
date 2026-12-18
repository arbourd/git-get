package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestShellCompletion(t *testing.T) {
	const prefix = "github.com/arbourd/"
	const repository = prefix + "git-get"
	cases := []struct {
		name, line, shell string
		commandIndex      int
		want, reject      []string
	}{
		{name: "repository", line: "git-get " + prefix, want: []string{repository}},
		{name: "repository via git -C", line: "git -C . get " + prefix, commandIndex: 3, want: []string{repository}},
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

	completionEnv(t)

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
					got := shellCompletion(t, shell, tc.line, tc.commandIndex)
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

func completionEnv(t *testing.T) {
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
	t.Setenv("HOME", t.TempDir())
}

func shellCompletion(t *testing.T, shell, line string, commandIndex int) map[string]bool {
	t.Helper()
	args := map[string][]string{
		"bash": {"--noprofile", "--norc", "-c", bashCompletion, "bash"},
		"fish": {"--no-config", "-c", fishCompletion},
		"zsh":  {"-dfc", zshCompletion, "zsh"},
		"pwsh": {"-NoProfile", "-NonInteractive", "-Command", powerShellCompletion},
	}
	shellArgs := args[shell]
	if shell == "bash" || shell == "zsh" {
		shellArgs = append(shellArgs, strings.Fields(line)...)
	}
	cmd := exec.CommandContext(t.Context(), shell, shellArgs...)
	cmd.Env = append(cmd.Environ(), "COMPLETION_LINE="+line, "BASH_ENV=", "COMPLETION_COMMAND_INDEX="+strconv.Itoa(commandIndex))
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s: %v\n%s", shell, err, exit.Stderr)
		}
		t.Fatalf("%s: %v", shell, err)
	}

	candidates := make(map[string]bool)
	for _, outputLine := range strings.Split(string(out), "\n") {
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
if (( COMPLETION_COMMAND_INDEX > 0 )); then
    words=("${COMP_WORDS[@]}")
    cword=$COMP_CWORD
    __git_cmd_idx=$COMPLETION_COMMAND_INDEX
fi
_git_get
printf '%s\n' "${COMPREPLY[@]}"`

const fishCompletion = `source completions/git-get.fish
complete --do-complete "$COMPLETION_LINE"`

// Git's Zsh wrapper decrements CURRENT without shifting words and sets cword.
const zshCompletion = `source completions/git-get.zsh || exit
compadd() {
    while (( $# )) && [[ $1 != -- ]]; do shift; done
    if (( $# > 1 )); then
        shift
        print -rl -- "$@"
    fi
}
words=("$@")
CURRENT=${#words[@]}
cur=${words[-1]}
unset cword
if [[ ${words[1]} == git ]]; then
    (( CURRENT-- ))
    cword=$CURRENT
    if (( COMPLETION_COMMAND_INDEX > 0 )); then
        __git_cmd_idx=$COMPLETION_COMMAND_INDEX
    fi
fi
_git_get`

const powerShellCompletion = `$ErrorActionPreference = 'Stop'
. ./completions/git-get.ps1
$line = $env:COMPLETION_LINE
(TabExpansion2 -inputScript $line -cursorColumn $line.Length).CompletionMatches | ForEach-Object { $_.CompletionText }`
