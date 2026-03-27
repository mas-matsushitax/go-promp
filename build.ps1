$ErrorActionPreference = "Stop"

Set-Location -Path $PSScriptRoot

$BinaryName = "promp"
$OutputWindows = "releases/latest/windows/${BinaryName}.exe"
$OutputLinux   = "releases/latest/linux/${BinaryName}"

# ビルドジョブを並列実行
$jobs = @(
    Start-Job -ScriptBlock {
        param($out)
        Set-Location $using:PWD
        $env:GOOS   = "windows"
        $env:GOARCH = "amd64"
        go build -o $out .
    } -ArgumentList $OutputWindows

    Start-Job -ScriptBlock {
        param($out)
        Set-Location $using:PWD
        $env:GOOS   = "linux"
        $env:GOARCH = "amd64"
        go build -o $out .
    } -ArgumentList $OutputLinux
)

Write-Host "Building for windows/amd64 -> $OutputWindows"
Write-Host "Building for linux/amd64   -> $OutputLinux"

$jobs | Wait-Job | ForEach-Object {
    $output = Receive-Job -Job $_ -ErrorAction SilentlyContinue
    if ($_.State -eq "Failed") {
        Write-Error "Build failed: $($_.ChildJobs[0].JobStateInfo.Reason.Message)"
    }
    Remove-Job -Job $_
}

Write-Host "Done."
