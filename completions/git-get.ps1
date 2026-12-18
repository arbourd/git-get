if (-not (Get-Variable -Name GitExtensionArgumentCompleters -Scope Global -ErrorAction SilentlyContinue)) {
    $global:GitExtensionArgumentCompleters = @{}
}
$global:GitExtensionArgumentCompleters['git-get'] = {
    param([string]$prefix, [string[]]$arguments)
    $positional = $false
    $repository = $false
    foreach ($argument in $arguments) {
        if (-not $positional -and $argument -ceq '--') {
            $positional = $true
        } elseif ($positional -or -not $argument.StartsWith('-')) {
            $repository = $true
        }
    }
    if (-not $positional -and $prefix.StartsWith('-')) {
        foreach ($name in '-h', '--help', '-v', '--verbose', '--version') {
            if ($name.StartsWith($prefix, [StringComparison]::Ordinal)) { $name }
        }
    } elseif (-not $repository) {
        git-get --complete "$prefix" 2>$null
    }
}

# PowerShell supports one completer per command. Route Git's subcommands through
# the same table so sourcing one extension does not replace another.
$gitExtensionCompleter = {
    param($wordToComplete, $commandAst, $cursorPosition)
    $command = [IO.Path]::GetFileNameWithoutExtension($commandAst.GetCommandName())
    $arguments = @($commandAst.CommandElements | Select-Object -Skip 1 | Where-Object {
        $_.Extent.EndOffset -lt $cursorPosition
    } | ForEach-Object {
        if ($_ -is [System.Management.Automation.Language.StringConstantExpressionAst]) {
            $_.Value
        } else {
            $_.Extent.Text
        }
    })

    $start = 0
    $directories = @()
    if ($command -eq 'git') {
        for (; $start -lt $arguments.Count; $start++) {
            $argument = $arguments[$start]
            if ($argument -cin @('-C', '-c', '--git-dir', '--work-tree', '--namespace', '--config-env')) {
                $start++
                if ($argument -ceq '-C' -and $start -lt $arguments.Count) {
                    $directories += $arguments[$start]
                }
                continue
            }
            if ($argument.StartsWith('-')) { continue }

            $command = "git-$argument"
            $start++
            break
        }
    }

    $complete = $global:GitExtensionArgumentCompleters[$command]
    if ($complete) {
        & $complete $wordToComplete @($arguments | Select-Object -Skip $start) $directories
    }
}

Register-ArgumentCompleter -Native -CommandName git-get, git-get.exe, git, git.exe -ScriptBlock $gitExtensionCompleter
