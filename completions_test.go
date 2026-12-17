package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type completionCase struct {
	name         string
	line         string
	commandIndex int
	want         []string
	notWant      []string
	shell        string
}

var completionCases = []completionCase{
	{
		name: "repository",
		line: "git-get github.com/arbourd/",
		want: []string{"github.com/arbourd/git-get"},
	},
	{
		name: "repository after -v",
		line: "git-get -v github.com/arbourd/",
		want: []string{"github.com/arbourd/git-get"},
	},
	{
		name: "repository via git get after -v",
		line: "git get -v github.com/arbourd/",
		want: []string{"github.com/arbourd/git-get"},
	},
	{
		name: "repository via git get after --verbose",
		line: "git get --verbose github.com/arbourd/",
		want: []string{"github.com/arbourd/git-get"},
	},
	{
		name:         "repository via git -C",
		line:         "git -C . get github.com/arbourd/",
		commandIndex: 3,
		want:         []string{"github.com/arbourd/git-get"},
	},
	{
		name:    "nothing after repository",
		line:    "git-get github.com/arbourd/git-get github.com/arbourd/",
		notWant: []string{"github.com/arbourd/git-get"},
	},
	{
		name:    "nothing after dash-prefixed repository",
		line:    "git-get -- -repo github.com/arbourd/",
		notWant: []string{"github.com/arbourd/git-get"},
	},
	{
		name:    "nothing after repository via git get",
		line:    "git get github.com/arbourd/git-get github.com/arbourd/",
		notWant: []string{"github.com/arbourd/git-get"},
	},
	{
		name:    "nothing after -v and repository via git get",
		line:    "git get -v github.com/arbourd/git-get github.com/arbourd/",
		notWant: []string{"github.com/arbourd/git-get"},
	},
	{
		name:    "nothing after repository via git.exe",
		line:    "git.exe get github.com/arbourd/git-get github.com/arbourd/",
		notWant: []string{"github.com/arbourd/git-get"},
		shell:   "pwsh",
	},
	{
		name: "flags",
		line: "git-get --v",
		want: []string{"--verbose", "--version"},
	},
	{
		name: "flags via git get",
		line: "git get --v",
		want: []string{"--verbose", "--version"},
	},
}

func TestBashCompletion(t *testing.T) {
	runCompletionCases(t, "bash", func(c completionCase) []string {
		wrapper := ""
		if c.commandIndex > 0 {
			wrapper = fmt.Sprintf(`words=("${COMP_WORDS[@]}"); cword=$COMP_CWORD; __git_cmd_idx=%d`, c.commandIndex)
		}
		return []string{"-c", fmt.Sprintf(`source completions/git-get.bash
COMP_WORDS=(%s)
COMP_CWORD=%d
%s
_git_get
printf '%%s\n' "${COMPREPLY[@]}"`, c.line, len(strings.Fields(c.line))-1, wrapper)}
	})
}

func TestFishCompletion(t *testing.T) {
	runCompletionCases(t, "fish", func(c completionCase) []string {
		return []string{"--no-config", "-c", fmt.Sprintf(`set -p fish_complete_path "$PWD/completions"
complete --do-complete %q`, c.line)}
	})
}

func TestZshCompletion(t *testing.T) {
	runCompletionCases(t, "zsh", func(c completionCase) []string {
		current := len(strings.Fields(c.line))
		wrapper := ""
		if strings.HasPrefix(c.line, "git ") {
			// Git's wrapper sets CURRENT and cword one below the index in words.
			current--
			wrapper = fmt.Sprintf("cword=%d", current)
			if c.commandIndex > 0 {
				wrapper += fmt.Sprintf("; __git_cmd_idx=%d", c.commandIndex)
			}
		}
		return []string{"-c", fmt.Sprintf(`source completions/git-get.zsh
compadd() { local a; for a in "$@"; do [[ -n $a && $a != -S && $a != -- ]] && print -r -- $a; done }
words=(%s)
CURRENT=%d
cur=${words[-1]}
%s
_git_get`, c.line, current, wrapper)}
	})
}

func TestPowerShellCompletion(t *testing.T) {
	runCompletionCases(t, "pwsh", func(c completionCase) []string {
		return []string{"-NoProfile", "-Command", fmt.Sprintf(`. ./completions/git-get.ps1
$line = '%s'
(TabExpansion2 -inputScript $line -cursorColumn $line.Length).CompletionMatches | ForEach-Object { $_.CompletionText }`, c.line)}
	})
}

func runCompletionCases(t *testing.T, shell string, shellArgs func(completionCase) []string) {
	t.Helper()
	if runtime.GOOS == "windows" && shell != "pwsh" {
		t.Skip("the Windows completion suite covers PowerShell")
	}
	requireCompletionShell(t, shell)

	env := completionEnv(t)
	for _, c := range completionCases {
		if c.shell != "" && c.shell != shell {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), shell, shellArgs(c)...)
			cmd.Env = env

			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("%s: %v", shell, err)
			}
			assertCompletionCandidates(t, string(out), c.want, c.notWant)
		})
	}
}

func requireCompletionShell(t *testing.T, shell string) {
	t.Helper()
	if _, err := exec.LookPath(shell); err != nil {
		t.Fatalf("completion tests require %s: %v", shell, err)
	}
}

func assertCompletionCandidates(t *testing.T, output string, want, reject []string) {
	t.Helper()
	candidates := make(map[string]bool)
	for line := range strings.Lines(output) {
		candidate, _, _ := strings.Cut(line, "\t")
		candidates[strings.TrimSpace(candidate)] = true
	}
	for _, candidate := range want {
		if !candidates[candidate] {
			t.Errorf("missing candidate %q in %q", candidate, output)
		}
	}
	for _, candidate := range reject {
		if candidates[candidate] {
			t.Errorf("unexpected candidate %q in %q", candidate, output)
		}
	}
}

// binDir holds the git-get binary shared by all completion tests; TestMain removes it.
var binDir string

var buildCompletionBinary = sync.OnceValues(func() (string, error) {
	var err error
	if binDir, err = os.MkdirTemp("", "git-get-bin"); err != nil {
		return "", err
	}
	bin := filepath.Join(binDir, "git-get")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, out)
	}
	return bin, nil
})

func TestMain(m *testing.M) {
	code := m.Run()
	if binDir != "" {
		_ = os.RemoveAll(binDir)
	}
	os.Exit(code)
}

func completionEnv(t *testing.T) []string {
	t.Helper()
	gitConfigGlobalFixture(t)
	bin, err := buildCompletionBinary()
	if err != nil {
		t.Fatal(err)
	}
	setupGetpath(t)
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())
	return os.Environ()
}
