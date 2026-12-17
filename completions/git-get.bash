_git_get() {
    local start=1
    [[ "${COMP_WORDS[0]}" == "git" ]] && start=2
    local index=$COMP_CWORD
    local -a args
    args=("${COMP_WORDS[@]}")
    if [[ -n ${__git_cmd_idx-} ]]; then
        args=("${words[@]}")
        index=$cword
        start=$((__git_cmd_idx + 1))
        compopt +o default +o bashdefault 2>/dev/null
    fi
    local cur="${args[index]}"
    local i candidate positional=0 repository=0
    COMPREPLY=()
    for ((i = start; i < index; i++)); do
        case "${args[i]}" in
            --) (( positional )) && repository=1; positional=1 ;;
            -*) (( positional )) && repository=1 ;;
            *) repository=1 ;;
        esac
    done
    if [[ "$cur" == -* ]] && (( !positional )); then
        while IFS= read -r candidate; do
            COMPREPLY+=("$candidate ")
        done < <(compgen -W '-h --help -v --verbose --version' -- "$cur")
        return
    fi
    (( repository )) && return

    # Both registrations use nospace. Add a space only for a full repository.
    while IFS= read -r candidate; do
        [[ $candidate == */ ]] || candidate="$candidate "
        COMPREPLY+=("$candidate")
    done < <(git-get --complete "$cur" 2>/dev/null)
}
complete -o nospace -F _git_get git-get
