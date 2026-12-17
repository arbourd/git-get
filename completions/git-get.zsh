#compdef git-get

_git_get() {
    emulate -L zsh
    # Index of git-get's first argument in $words (git get <repo> vs git-get <repo>).
    local start=2 i
    [[ "${words[1]}" == git ]] && start=3
    # Under git's zsh wrapper CURRENT is shifted down by one but $words is not; cword is the real index - 1.
    [[ -n ${__git_cmd_idx-} ]] && start=$((__git_cmd_idx + 2))
    local pos=${cword:+$((cword + 1))}
    pos=${pos:-$CURRENT}
    local prefix="${cur-${words[$CURRENT]}}"
    local positional=0 repository=0
    for (( i = start; i < pos; i++ )); do
        case "${words[i]}" in
            --) (( positional )) && repository=1; positional=1 ;;
            -*) (( positional )) && repository=1 ;;
            *) repository=1 ;;
        esac
    done
    if [[ "$prefix" == -* ]] && (( !positional )); then
        compadd -- -h --help -v --verbose --version
        _ret=0
        return
    fi
    (( repository )) && { _ret=0; return }
    local completions
    completions=($(git-get --complete "$prefix" 2>/dev/null))
    compadd -S "" -- ${(M)completions:#*/}
    compadd -- ${completions:#*/}
    _ret=0
}

_git-get() { _git_get "$@"; }

if (( ${+compstate} )); then
    _git_get "$@"
elif (( ${+functions[compdef]} )); then
    compdef _git_get git-get
fi
