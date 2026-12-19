if (( BASH_VERSINFO[0] < 4 )); then
    return
fi

# Decode shell quoting without expanding the word.
_git_get_unquote() {
    local word=$1 quote="" char i escape decoded
    REPLY=""
    REPLY_RETAINED=""
    for ((i = 0; i < ${#word}; i++)); do
        char=${word:i:1}
        if [[ $quote == ansi ]]; then
            if [[ $char == "'" ]]; then
                quote=""
            elif [[ $char == \\ && ${word:i+1} =~ ^(x[[:xdigit:]]{1,2}|u[[:xdigit:]]{1,4}|U[[:xdigit:]]{1,8}|[0-7]{1,3}|[abefnrtvE\\]) ]]; then
                escape=${BASH_REMATCH[1]}
                [[ $escape != [0-7]* ]] || escape=0$escape
                printf -v decoded '%b' "\\$escape"
                REPLY+=$decoded
                ((i += ${#BASH_REMATCH[1]}))
            elif [[ $char == \\ && ( ${word:i+1:1} == "'" || ${word:i+1:1} == '"' || ${word:i+1:1} == '?' ) ]]; then
                ((i++))
                REPLY+=${word:i:1}
            else
                REPLY+=$char
            fi
        elif [[ $quote == "'" ]]; then
            if [[ $char == "'" ]]; then quote=""; else REPLY+=$char; fi
        elif [[ $char == \\ ]]; then
            if (( i + 1 < ${#word} )); then
                ((i++))
                char=${word:i:1}
                if [[ $quote == '"' && $char != '$' && $char != '`' && $char != '"' && $char != '\' && $char != $'\n' ]]; then
                    REPLY+='\'
                fi
                REPLY+=$char
            fi
        elif [[ -n $quote ]]; then
            if [[ $char == "$quote" ]]; then quote=""; else REPLY+=$char; fi
        elif [[ $char == '$' && ${word:i+1:1} == "'" ]]; then
            REPLY_RETAINED=$REPLY
            quote=ansi
            ((i++))
        elif [[ $char == "'" || $char == '"' ]]; then
            REPLY_RETAINED=$REPLY
            quote=$char
        else
            REPLY+=$char
        fi
    done
    REPLY_QUOTE=$quote
}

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

    local REPLY REPLY_QUOTE REPLY_RETAINED quoted=0 directory=0
    _git_get_unquote "$cur"
    cur=$REPLY
    [[ -n $REPLY_QUOTE ]] && quoted=1

    # Both registrations use nospace. Add a space only for a full repository.
    while IFS= read -r candidate; do
        directory=0
        [[ $candidate == */ ]] && directory=1
        if (( !quoted )); then
            printf -v candidate '%q' "$candidate"
            (( directory )) || candidate="$candidate "
        else
            candidate=${candidate#"$REPLY_RETAINED"}
        fi
        COMPREPLY+=("$candidate")
    done < <(git-get --complete "$cur" 2>/dev/null)
    if (( quoted )); then
        compopt -o filenames 2>/dev/null
        if [[ ${#COMPREPLY[@]} -eq 1 && directory -eq 0 ]]; then
            compopt +o nospace 2>/dev/null
        fi
    fi
}
complete -o nospace -F _git_get git-get
