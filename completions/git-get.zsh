#compdef git-get

_git_get() {
    emulate -L zsh
    local start=2 i
    [[ "${words[1]}" == git ]] && start=3
    # The Git wrapper shifts CURRENT, so use cword to index the original words.
    [[ -n ${__git_cmd_idx-} ]] && start=$((__git_cmd_idx + 2))
    local pos=${cword:+$((cword + 1))}
    pos=${pos:-$CURRENT}
    local prefix="${cur-${words[$CURRENT]}}"
    local positional=0 repository=0
    _ret=0
    for (( i = start; i < pos; i++ )); do
        case "${words[i]}" in
            --) (( positional )) && repository=1; positional=1 ;;
            -*) (( positional )) && repository=1 ;;
            *) repository=1 ;;
        esac
    done
    if [[ "$prefix" == -* ]] && (( !positional )); then
        compadd -- -h --help -v --verbose --version
        return 0
    fi
    (( repository )) && return 0
    local -a completions
    completions=("${(@f)$(git-get --complete "$prefix" 2>/dev/null)}")
    compadd -S "" -- ${(M)completions:#*/}
    compadd -- ${completions:#*/}
    return 0
}

_git-get() { _git_get "$@"; }

if (( ${+compstate} )); then
    _git_get "$@"
elif (( ${+functions[compdef]} )); then
    compdef _git_get git-get
fi
