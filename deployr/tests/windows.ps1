# Disposable Windows runner only. No disk partitioning or boot configuration.
$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
if($env:GITHUB_ACTIONS -ne 'true'){throw 'CI only'}
function Check([string]$name){if($LASTEXITCODE){throw "$name returned $LASTEXITCODE"}}
$kit=[Environment]::GetFolderPath('ProgramFilesX86')+'\Windows Kits\10\Assessment and Deployment Kit'
$pe="$kit\Windows Preinstallation Environment"
$tools="$kit\Deployment Tools\amd64\Oscdimg"
foreach($id in 2289980,2289981){
    $setup=if($id -eq 2289980){'adksetup.exe'}else{'adkwinpesetup.exe'}
    $feature=if($id -eq 2289980){'OptionId.DeploymentTools'}else{'OptionId.WindowsPreinstallationEnvironment'}
    Write-Host "Installing $feature"
    Invoke-WebRequest "https://go.microsoft.com/fwlink/?linkid=$id" -UseBasicParsing -OutFile "$env:RUNNER_TEMP\$setup"
    $sig=Get-AuthenticodeSignature "$env:RUNNER_TEMP\$setup"
    if($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'O=Microsoft Corporation,'){throw 'Unexpected setup signature'}
    $pr=Start-Process "$env:RUNNER_TEMP\$setup" -ArgumentList "/quiet /norestart /features $feature" -Wait -PassThru
    if($pr.ExitCode -notin 0,3010){throw "$setup failed $($pr.ExitCode)"}
}
$lab="$env:RUNNER_TEMP\Deployr Lab"
New-Item $lab -ItemType Directory | Out-Null
Copy-Item *.ps1,Deployr.exe $lab
Set-Location $lab
mkdir ISO,Data,Boot,Drivers,Fixture | Out-Null
mkdir Drivers\WinPE,Drivers\Common,Fixture\sources | Out-Null
& dism.exe /Export-Image "/SourceImageFile:$pe\amd64\en-us\winpe.wim" /SourceIndex:1 "/DestinationImageFile:$lab\Fixture\sources\install.wim" '/DestinationName:Windows 11 CI fixture'
Check 'fixture export'
& "$tools\oscdimg.exe" -m -o -u2 Fixture ISO\test.iso
Check oscdimg
@{IP='192.168.10.5';ISO='test.iso';Index=1;Apps=@();BootEx=$true} | ConvertTo-Json | Set-Content profile.json -Encoding UTF8
& powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File .\build.ps1 -Inspect
Check inspect
& powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File .\build.ps1
Check build
foreach($file in 'Data\ready.json','Data\boot.wim','Data\install.wim','Data\drivers.zip','Data\Deployr.iso','Boot\snponly.efi','Boot\snponly-shim.efi'){
    if(!(Test-Path $file)){throw "Missing $file"}
}
if((Get-DiskImage -ImagePath "$lab\ISO\test.iso").Attached){throw 'ISO left mounted'}
Write-Host 'PASS ADK smoke test with WinPE fixture'
