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
. "$PSScriptRoot\load.ps1"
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
if($env:DEPLOYR_LOAD -eq '1'){$hashes=New-LoadFixture}
$uri='http://127.0.0.1:8787'
$proc=Start-Process "$lab\Deployr.exe" -WorkingDirectory $lab -PassThru
try {
    Start-Sleep 3
    $html=(Invoke-WebRequest "$uri/" -UseBasicParsing).Content
    if($html -notmatch "'X-Deployr':'([0-9a-f]{32})'"){throw 'No token'}
    $headers=@{'X-Deployr'=$Matches[1]}
    function State {Invoke-RestMethod "$uri/state" -Headers $headers}
    $ip=(State).ips | Select-Object -First 1
    if(!$ip){throw 'Missing private IPv4'}
    function Job([string]$path,[int]$index){
        $body=@{IP=$ip;ISO='test.iso';Index=$index;Apps=@();Offline=$true;ThisPC=$true;Patches=@();BootEx=$true} | ConvertTo-Json
        Invoke-RestMethod "$uri/$path" -Method Post -Headers $headers -Body $body -ContentType 'application/json' | Out-Null
        $seen=$false
        $samples=0
        $lastBytes=0
        do {
            Start-Sleep 1
            $s=State
            if($s.progress.Stage -eq 'Pack drivers.zip' -and $s.progress.Done -gt $lastBytes){
                $lastBytes=$s.progress.Done
                $samples++
                if(($samples % 30) -eq 1){Write-Host "ZIP: $lastBytes / $($s.progress.Total) bytes"}
            }
            if($s.busy -and ($s.events -match '>> ')){$seen=$true}
        } while($s.busy)
        if($index -eq 99){
            if(!$s.jobError -or $s.ready){throw 'Bad index accepted'}
            Write-Host 'PASS invalid index'
        } elseif($s.jobError -or ($path -eq 'build' -and (!$s.ready -or !$seen))){
            throw "Build or live logging failed $($s.jobError)"
        } elseif($env:DEPLOYR_LOAD -eq '1' -and $path -eq 'build'){
            if($samples -lt 3){throw 'Missing intermediate progress updates'}
            Write-Host "PASS live ZIP samples: $samples"
        }
    }
    Job 'inspect' 1
    Job 'build' 99
    Job 'build' 1
    $saved=(State).saved
    if(!$saved.Offline -or !$saved.ThisPC){throw 'Profile options lost'}
} finally {
    if(!$proc.HasExited){Stop-Process -Id $proc.Id}
    if(Test-Path Data\Deployr.log){Get-Content Data\Deployr.log | Where-Object {$_ -match '>> |ERROR|Ready:|failed|^At |^Image |^Running '}}
}
foreach($file in 'Data\ready.json','Data\boot.wim','Data\install.wim','Data\drivers.zip','Data\Deployr.iso','Boot\snponly.efi','Boot\snponly-shim.efi'){
    if(!(Test-Path $file)){throw "Missing $file"}
}
if((Get-DiskImage -ImagePath "$lab\ISO\test.iso").Attached){throw 'ISO left mounted'}
Write-Host 'PASS ADK smoke test with WinPE fixture'
$log=Get-Content Data\Deployr.log -Raw
foreach($message in '>> Pack drivers.zip','>> SHA256 install.wim','>> SHA256 drivers.zip','PROGRESS '){
    if(!$log.Contains($message)){throw "Missing progress $message"}
}
Write-Host 'PASS EXE received progress for zip and checksums'

if($env:DEPLOYR_LOAD -eq '1'){Test-LoadFixture $hashes}
