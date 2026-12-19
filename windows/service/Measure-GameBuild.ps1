# Operator-side evidence for catalog review. Never execute the candidate.
#Requires -Version 7.4
[CmdletBinding()]
param([Parameter(Mandatory)][string]$LiteralPath)
$ErrorActionPreference = 'Stop'
if (-not $IsWindows -or $LiteralPath -notmatch '^[a-zA-Z]:[\\/][^:]+$') {
    throw 'Expected an absolute local Windows executable path'
}
$path = [IO.Path]::GetFullPath($LiteralPath)
$drive = [IO.DriveInfo]::new([IO.Path]::GetPathRoot($path))
if ($drive.DriveType -ne [IO.DriveType]::Fixed) { throw 'Expected a fixed volume' }
$file = [IO.FileInfo]::new($path)
if (-not $file.Exists -or $file.Name -cnotmatch '^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,119}\.([Ee][Xx][Ee])$') {
    throw 'Unsupported executable name'
}
for ($item = $file.Directory; $null -ne $item; $item = $item.Parent) {
    if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Linked directory' }
}
if ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Linked executable' }

# Only use an operator-controlled staging directory. Hold the image read-only
# through the signature, version and content measurements.
$stream = [IO.File]::Open($path, 'Open', 'Read', 'Read')
try {
    $signature = Get-AuthenticodeSignature -LiteralPath $path
    if ($signature.Status -ne 'Valid' -or $null -eq $signature.SignerCertificate) {
        throw 'A trusted signature is required'
    }
    $version = [Diagnostics.FileVersionInfo]::GetVersionInfo($path)
    $parts = @($version.FileMajorPart, $version.FileMinorPart, $version.FileBuildPart, $version.FilePrivatePart)
    if (($parts -join '.') -eq '0.0.0.0') { throw 'Missing file version' }
    $publisher = [Security.Cryptography.SHA256]::HashData($signature.SignerCertificate.RawData)
    $application = [Security.Cryptography.SHA256]::HashData($stream)
    [ordered]@{
        Platform = 'windows'
        Image = $file.Name.ToLowerInvariant()
        Version = $parts -join '.'
        Publisher = [Convert]::ToHexString($publisher).ToLowerInvariant()
        Application = [Convert]::ToHexString($application).ToLowerInvariant()
    } | ConvertTo-Json -Compress
} finally {
    $stream.Dispose()
}
