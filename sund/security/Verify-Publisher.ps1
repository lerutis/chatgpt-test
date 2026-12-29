# Verification only. Use with a future, independently reviewed Authenticode release.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$File,
    [Parameter(Mandatory)][ValidatePattern('^[0-9A-Fa-f]{64}$')][string]$PublisherCertSHA256
)
$ErrorActionPreference = 'Stop'
$signature = Get-AuthenticodeSignature -LiteralPath $File
if ($signature.Status -ne 'Valid' -or $signature.SignatureType -ne 'Authenticode') {
    throw 'Missing or invalid embedded Authenticode signature.'
}
if (!$signature.SignerCertificate -or !$signature.TimeStamperCertificate) {
    throw 'Missing signer or timestamp.'
}
$sha = [System.Security.Cryptography.SHA256]::Create()
try {
    $actual = [BitConverter]::ToString($sha.ComputeHash($signature.SignerCertificate.RawData)).Replace('-','')
} finally { $sha.Dispose() }
if ($actual -ne $PublisherCertSHA256) { throw 'Unexpected publisher certificate.' }
Write-Output "Verified Authenticode signature and timestamp. Publisher certificate SHA256 $actual"
