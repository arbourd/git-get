# AGENTS.md

## Change behavior

- Before changing clone paths, remote parsing, or completion, read [ARCHITECTURE.md](ARCHITECTURE.md). Update it if the command flow changes.
- Use `github.com/ldez/go-git-cmd-wrapper/v2` for Git operations. Keep it as the only external dependency.
- Keep the clone path alone on stdout. Send progress and verbose logs to stderr. The Git wrapper buffers output with `CombinedOutput`. Format URLs with `redact` and raw remote input with `get.RedactRemote` in logs and errors. Wrap errors with `fmt.Errorf("context: %w", err)`.
- Validate a new remote with `ls-remote` before creating directories. Keep destination paths within the clone root. Expand bare `~` and paths starting with `~/` or, on Windows, `~\`. Use `errors.Is(err, fs.ErrNotExist)` for missing paths.
- Preserve a lone `-v` as a version request and `-v` with a repository as verbose output. Keep `--complete` internal to the completion scripts.

## Test locally

- Use the package-local `gitConfigGlobalFixture(t)` to isolate global Git configuration.
- If network tests cannot run, use `go test -race -short ./...` and report that you skipped them. Guard network tests with `testing.Short()`. The `clone ssh github` case needs local GitHub SSH access because CI rewrites SSH to HTTPS.
- For manual clone tests, set `GETPATH` to a temporary directory so clones stay out of your normal clone root.
- For offline clone tests, use a temporary bare remote and a Git URL rewrite. See `TestRunVerbose` in [main_test.go](main_test.go).
- Test completion changes through the built binary and shell scripts. Use `completionEnv` to isolate the clone root and home directory. Install Bash, Fish, and Zsh before you run the completion tests. The tests skip on Windows.

## Update CLI documentation

- For user-facing CLI changes, update the affected `usage` text in `main.go`, [man page](man/git-get.1), [README](README.md), and [bundled skill](skills/git-get/SKILL.md).

## Validate changes

For GoReleaser changes, run `goreleaser check`. If archive contents change, use a local snapshot to make sure the archive includes the agent skill under `skills/`.

For Go changes, run these checks before reporting completion.

```sh
go vet ./...
go test -race ./...
golangci-lint run
govulncheck ./...
```

Report failures or skipped checks.

- For workflow changes, run `actionlint`.
- For changes to `.github/renovate.json`, run `npx --yes --package renovate -- renovate-config-validator --strict`.

## GitHub Release

Use the installed `github-release` skill. Agents must never push tags or publish releases.

Include commits that change the `git-get` command, flags, behavior, or output, or the installed files under `completions/`, `man/`, and `skills/`. Skip commits that change only tests, `README.md`, `AGENTS.md`, `ARCHITECTURE.md`, `.agents/`, `.github/`, or Go module and Renovate updates that do not change behavior.
