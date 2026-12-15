# ARCHITECTURE.md

`git-get` clones a remote repository into a directory tree organized by host and path. It prints the local repository path for callers to use. For the full command reference, see [README.md](README.md) and [man/git-get.1](man/git-get.1).

## Project structure

| Path | Responsibility |
| --- | --- |
| [main.go](main.go) | Parses arguments and handles output and progress. |
| [get/get.go](get/get.go) | Resolves the clone root, maps remotes to local paths, and runs Git. |
| [get/complete.go](get/complete.go) | Finds local path matches for shell completion. |
| [completions](completions) | Connects supported shells to the completion command. |

## Command flow

`run` sends a clone request to `clone`. `AbsolutePath` resolves the clone root from `GETPATH`, the global Git setting `get.path`, or `~/src`, in that order.

`ParseURL` normalizes the remote, including SCP-style SSH addresses. `Directory` maps the host and repository path to a relative path under the clone root. It uses `filepath.IsLocal` to reject paths that escape that root through `..`.

`Clone` reuses a destination that contains `.git` and rejects an existing destination without it. For a new destination, it runs `git ls-remote` before creating parent directories and invoking `git clone`.

Shell completion follows a separate path. The shell scripts call `Complete` through the CLI, and it scans the same clone root for local matches one path segment at a time.

## External integrations

The Git command wrapper reads global Git configuration and runs the remote check and clone. Git handles network access and authentication. The CLI reserves standard output for the resulting path during a clone. Progress and verbose Git output use standard error.

### Credentials

`redact` removes URL user information from printed command lines and error messages. It keeps an SSH username when the URL has no password. `RedactRemote` also handles raw inputs that fail URL parsing.

## Testing

[main_test.go](main_test.go) covers argument parsing and verbose output. [get/get_test.go](get/get_test.go) covers path mapping, credential handling, and cloning. Offline clone tests redirect a remote URL to a temporary bare repository. [completions_test.go](completions_test.go) runs the built binary through shell completion scripts.
