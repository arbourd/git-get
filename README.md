# git-get

`git get` clones repositories into folders organized by host and path.

## Installation

Requires Git 2.0 or newer.

Install with Homebrew.

```sh
brew install arbourd/tap/git-get
```

Or install with Go.

```sh
go install github.com/arbourd/git-get@latest
```

### Shell completions

Homebrew installs shell completions automatically.
The [release archives](https://github.com/arbourd/git-get/releases) include completion scripts in `completions/`.

- Bash: Source `completions/git-get.bash` from `~/.bashrc`. Load Git's Bash completion first if you use `git get`.
- Zsh: Source `completions/git-get.zsh` from `~/.zshrc` after `compinit`.
- Fish: Copy `completions/git-get.fish` to `~/.config/fish/completions/`.
- PowerShell: Dot-source `completions/git-get.ps1` from your profile. Load any other Git completer first.

## Usage

### Clone a repository

Clone a repository under `~/src` and print its local path.

```sh
git get github.com/arbourd/git-get
```

The command prints `~/src/github.com/arbourd/git-get`.

### Clone and enter a repository

```sh
cd "$(git get github.com/arbourd/git-get)"
```

### Change the clone directory

Set a different base directory with Git configuration.

```sh
git config --global get.path "~/dev"
```

Set the `GETPATH` environment variable to override `get.path`.

```sh
GETPATH=~/corp-dev git get github.com/arbourd/git-get
```

### Clone over SSH

A repository without a protocol (`github.com/arbourd/git-get`) is cloned over HTTPS. To use SSH instead, redirect with [`insteadOf`](https://git-scm.com/docs/git-config#Documentation/git-config.txt-urlltbasegtinsteadOf).

```sh
git config --global url.ssh://git@github.com/.insteadOf https://github.com/
```

## Documentation

Run `git get -h` for usage. If you installed the man page, run `git get --help` to read it.
See [ARCHITECTURE.md](ARCHITECTURE.md) for an overview of the code.

## Agent skill

See the [`git-get` agent skill](skills/git-get/SKILL.md).

## License

[MIT License](LICENSE)
