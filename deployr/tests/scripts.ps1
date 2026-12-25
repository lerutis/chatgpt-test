$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -ne 'true'){throw 'CI only'}
$dir=New-Item -ItemType Directory -Path "$env:RUNNER_TEMP\Script tests"
Copy-Item progress.ps1,setup.ps1,patches.ps1,client.ps1,export.ps1,finish.ps1 $dir
Set-Location $dir
try {
    & .\client.ps1
    throw 'Client ran outside PE'
} catch {if($_.Exception.Message -ne 'WinPE only'){throw}}
Write-Host 'PASS client refuses normal Windows'
@{Extensions=$true;Dark=$true;Left=$true;Updates=$false;Apps=@();ThisPC=$true;Hidden=$true;Compact=$true;FullPath=$true;NoTips=$true;NoGameCapture=$true;NoWidgets=$true;NoAds=$true;NoSearch=$true} | ConvertTo-Json | Set-Content profile.json -Encoding UTF8
& .\finish.ps1
if((Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced').HideFileExt -ne 0){throw 'Finish did not set preferences'}
Write-Host 'PASS finish without WinGet or Windows Update'
& .\export.ps1 | Out-Null
Write-Host 'PASS local driver export'
$key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced'
if((Get-ItemProperty $key).LaunchTo -ne 1 -or (Get-ItemProperty $key).UseCompactMode -ne 1){throw 'Explorer settings missing'}
if((Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo').Enabled -ne 0){throw 'Ad ID still enabled'}
Write-Host 'PASS Explorer and privacy settings'
. .\setup.ps1
$win=Join-Path $PWD 'FakeWindows'
Set-OfflineOobe $win $false
if(Test-Path $win){throw 'Standard mode changed the image'}
Set-OfflineOobe $win $true
[xml]$xml=Get-Content "$win\Panther\Unattend.xml" -Raw
$settings=$xml.unattend.settings
if($settings.pass -ne 'oobeSystem' -or $settings.component.OOBE.HideOnlineAccountScreens -ne 'true' -or $settings.component.OOBE.HideWirelessSetupInOOBE -ne 'true' -or $xml.OuterXml -match 'Password|AutoLogon'){throw 'Invalid OOBE answer'}
try {Set-OfflineOobe $win $true;throw 'Overwrite'} catch {if($_.Exception.Message -notlike 'Existing answer*'){throw}}
function Read-Host {return $script:choiceTest}
$script:choiceTest=''
if(!(Select-OfflineMode $true) -or (Select-OfflineMode $false)){throw 'Invalid defaults'}
$script:choiceTest='2'
if(Select-OfflineMode $true){throw 'Standard override failed'}
$script:choiceTest='1'
if(!(Select-OfflineMode $false)){throw 'Offline override failed'}
Write-Host 'PASS offline choices, OOBE XML and standard mode'
. .\patches.ps1
mkdir Data,Patches | Out-Null
$script:commands=@()
function Step($label){}
function Run($file,[string[]]$a){
    $script:commands+=($a -join ' ')
    if($script:failPackage -and $a -contains '/Add-Package'){throw 'Bad fixture'}
}
$sample=@('01.msu','02.msu')
foreach($n in $sample){Set-Content "Patches\$n" 'mock'}
Add-OfflinePatches "$PWD" $sample
if($commands.Count -ne 4 -or $commands[1] -notlike '*01.msu*' -or $commands[2] -notlike '*02.msu*' -or $commands[3] -notlike '*/Commit*'){throw 'Invalid DISM sequence'}
$script:failPackage=$true
try {Add-OfflinePatches "$PWD" $sample;throw 'Failed to stop'}catch{if($_.Exception.Message -ne 'Bad fixture'){throw}}
if($commands[-1] -notlike '*/Discard*'){throw 'Missing cleanup'}
Write-Host 'PASS mocked DISM package order and failure cleanup'
. .\progress.ps1
mkdir Drivers | Out-Null
$target="$PWD\Data\drivers.zip"
New-DriverZip "$PWD\Drivers" $target
if((Get-ProgressHash $target) -ne (Get-FileHash $target).Hash){throw 'Empty archive hash'}
mkdir 'Drivers\Latitude 5420' | Out-Null
$source="$PWD\Drivers\Latitude 5420\test.bin"
[IO.File]::WriteAllBytes($source,(New-Object byte[] 3200017))
Set-Content "$PWD\Drivers\test.inf" 'fixture'
New-DriverZip "$PWD\Drivers" $target
[IO.Compression.ZipFile]::ExtractToDirectory($target,"$PWD\Extracted")
foreach($file in 'Latitude 5420\test.bin','test.inf'){
    if((Get-ProgressHash "$PWD\Extracted\$file") -ne (Get-FileHash "$PWD\Drivers\$file").Hash){throw "Roundtrip failed $file"}
}
if((Get-ProgressHash $target) -ne (Get-FileHash $target).Hash){throw 'Archive hash'}
Write-Host 'PASS streamed ZIP, extraction and hash compatibility'
