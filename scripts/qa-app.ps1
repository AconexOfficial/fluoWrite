#Requires -Version 7.0
param(
    [Parameter(Mandatory, Position = 0)]
    [ValidateSet('prepare', 'start', 'status', 'quit', 'relaunch')]
    [string]$Action,

    [Parameter(Mandatory, Position = 1)]
    [ValidatePattern('^[a-z0-9][a-z0-9-]{0,63}$')]
    [string]$RunId
)

$ErrorActionPreference = 'Stop'
if (-not $IsWindows) { throw 'Native QA launcher requires Windows.' }

$repo = Split-Path -Parent $PSScriptRoot
# Prefix the run directory so Windows reserved device names cannot be selected.
$run = Join-Path $repo ".slim/qa/run-$RunId"
$exe = Join-Path $run 'fluowrite.exe'
$manuscripts = Join-Path $run 'manuscripts'
$profile = Join-Path $run 'webview'

function Get-RunProcess {
    Get-Process -Name fluowrite -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -eq $exe }
}

function Start-Run {
    if (Get-RunProcess) { throw "Run $RunId is already running." }
    $launch = [System.Diagnostics.ProcessStartInfo]::new($exe)
    $launch.WorkingDirectory = $run
    $launch.Environment['FLUOWRITE_QA_LIBRARY'] = $manuscripts
    # Keep local WebView settings isolated across launches.
    $launch.Environment['WEBVIEW2_USER_DATA_FOLDER'] = $profile
    $launch.Environment.Remove('WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS') | Out-Null
    $process = [System.Diagnostics.Process]::Start($launch)
    try {
        $deadline = [System.Diagnostics.Stopwatch]::StartNew()
        do {
            $process.Refresh()
            if ($process.HasExited) { throw "The app exited during startup (code $($process.ExitCode))." }
            if ($process.MainWindowHandle -ne [IntPtr]::Zero) { return }
            Start-Sleep -Milliseconds 100
        } while ($deadline.Elapsed.TotalSeconds -lt 10)
        throw "No main window appeared for PID $($process.Id). Inspect the app before retrying."
    } finally {
        $process.Dispose()
    }
}

function Close-Run {
    $process = Get-RunProcess
    if (-not $process) { return }
    if (-not $process.CloseMainWindow() -or -not $process.WaitForExit(5000)) {
        throw 'The app did not quit. Check for a modal dialog or an unsaved-work prompt, then retry.'
    }
}

if ($Action -eq 'prepare') {
    $candidate = Join-Path $repo 'bin/desktop-qa/fluowrite.exe'
    if (-not (Test-Path -LiteralPath $candidate -PathType Leaf)) {
        throw 'Build the Windows candidate: wails3 task build EXTRA_TAGS=desktop_qa BIN_DIR=bin/desktop-qa'
    }
    $buildInfo = go version -m $candidate
    if ($LASTEXITCODE -or -not ($buildInfo -match '\s-tags=(?:[^,\s]+,)*desktop_qa(?:,|\s|$)')) {
        throw 'The candidate is missing the desktop_qa build tag.'
    }
    New-Item -Path $run -ItemType Directory | Out-Null
    New-Item -Path $manuscripts -ItemType Directory | Out-Null
    Copy-Item -LiteralPath $candidate -Destination $exe
}

if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw "Run $RunId is not prepared."
}

$lock = [System.IO.File]::Open((Join-Path $run 'launcher.lock'), 'OpenOrCreate', 'ReadWrite', 'None')
try {
    switch ($Action) {
        'start' { Start-Run }
        'quit' { Close-Run }
        'relaunch' {
            Close-Run
            Start-Run
        }
    }

    $process = Get-RunProcess
    [pscustomobject]@{
        RunId = $RunId
        ProcessId = $process.Id
        ManuscriptDirectory = $manuscripts
        EvidenceDirectory = $run
    } | ConvertTo-Json
} finally {
    $lock.Dispose()
}
