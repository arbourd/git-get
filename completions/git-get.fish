function __fish_gitget_completion
    git-get --complete (commandline -ct) 2>/dev/null
end

# True while no repository has been given yet.
function __fish_gitget_needs_repo
    set -l i 0
    set -l positional 0
    for t in (commandline -opc)
        set i (math $i + 1)
        test $i -eq 1; and continue
        if test $positional -eq 0
            if test "$t" = --
                set positional 1
                continue
            end
            string match -q -- '-*' $t; and continue
        end
        return 1
    end
    return 0
end

complete -c git-get -f
complete -c git-get -o h -l help -f -d 'Show help'
complete -c git-get -o v -l verbose -f -d 'Show git commands and output'
complete -c git-get -l version -f -d 'Show version'
complete -c git-get -f -n '__fish_gitget_needs_repo' -a "(__fish_gitget_completion)"
