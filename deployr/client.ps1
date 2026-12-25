$ErrorActionPreference='Stop'
if($env:SystemDrive -ne 'X:' -or !(Test-Path 'HKLM:\SYSTEM\CurrentControlSet\Control\MiniNT')){throw 'WinPE only'}
function Run($file,[string[]]$a){
    & $file @a
    if($LASTEXITCODE){throw "$file failed ($LASTEXITCODE)"}
}
function Target {
    $all=@(Get-Disk | Where-Object BusType -ne 'USB')
    if($all.Count -ne 1){throw 'Expected exactly one internal disk. Check storage drivers and disconnect extra disks.'}
    $d=$all[0]
    if($d.BusType -notin 'NVMe','SATA','RAID','SAS','ATA','SCSI' -or $d.IsReadOnly -or $d.IsOffline -or $d.IsBoot -or $d.IsSystem -or $d.Size -lt 64GB){throw 'Disk unsuitable'}
    return $d
}
Run wpeutil.exe @('UpdateBootInfo')
if((Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control').PEFirmwareType -ne 2){throw 'UEFI required'}
$p=Get-Content X:\profile.json -Raw | ConvertFrom-Json
$url="http://$($p.IP):8788"
$pc=Get-CimInstance Win32_ComputerSystem
$model=($pc.Model -replace '[^a-zA-Z0-9 _-]','_').Trim()
$d=Target
if(Get-PSDrive S,W,R -ErrorAction SilentlyContinue){throw 'Drive letter S, W or R already used'}
$web=New-Object Net.WebClient
$web.Proxy=$null
$required=0
foreach($file in 'install.wim','drivers.zip'){
    $request=[Net.WebRequest]::Create("$url/$file")
    $request.Method='HEAD'
    $request.Proxy=$null
    $response=$request.GetResponse()
    $length=$response.ContentLength
    $response.Close()
    if($length -le 0){throw "Missing $file"}
    $required+=$length
}
if($d.Size -lt ($required*2+40GB)){throw 'Insufficient space'}
Write-Host "Deployr | $model | $($p.Edition) | $url"
$d | Format-List Number,FriendlyName,SerialNumber,BusType,Size
. X:\setup.ps1
$offline=Select-OfflineMode ([bool]$p.Offline)
if($offline){Write-Host 'Lokalt konto. Behall kabeln tills installationen startar om.'}
$confirm="RADERA $($d.Number) $(Get-Random -Minimum 1000 -Maximum 9999)"
Write-Host 'ALL DATA ON THIS DISK WILL BE LOST. Enter = abort.' -ForegroundColor Yellow
if((Read-Host "Type $confirm") -cne $confirm){return}
$check=Target
if($check.Number -ne $d.Number -or $check.UniqueId -ne $d.UniqueId -or $d.Size -ne $check.Size){throw 'Disk changed'}
@"
select disk $($d.Number)
clean
convert gpt
create partition efi size=300
format quick fs=fat32 label=System
assign letter=S
create partition msr size=16
create partition primary
shrink minimum=1536
format quick fs=ntfs label=Windows
assign letter=W
create partition primary
format quick fs=ntfs label=Recovery
assign letter=R
set id=de94bba4-06d1-4d40-a16a-bfd50179d6ac
gpt attributes=0x8000000000000001
"@ | Set-Content X:\disk.txt -Encoding Ascii
Run diskpart.exe @('/s','X:\disk.txt')
foreach($letter in 'S','W','R'){if((Get-Partition -DriveLetter $letter).DiskNumber -ne $d.Number){throw 'Wrong volume'}}
mkdir W:\Deployr | Out-Null
Set-Location W:\Deployr
foreach($file in 'install.wim','drivers.zip'){
    Write-Host "Downloading $file"
    $web.DownloadFile("$url/$file","W:\Deployr\$file")
    $expected=if($file -eq 'install.wim'){$p.ImageHash}else{$p.DriverHash}
    if((Get-FileHash $file).Hash -ne $expected){throw 'Invalid download. Rebuild boot media.'}
}
Run dism.exe @('/Apply-Image','/ImageFile:W:\Deployr\install.wim','/Index:1','/ApplyDir:W:\','/CheckIntegrity')
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::ExtractToDirectory('W:\Deployr\drivers.zip','W:\Deployr\Drivers')
foreach($dir in @('WinPE','Common',$model) | Select-Object -Unique){
    if($dir -and (Get-ChildItem "Drivers\$dir" -Recurse -Filter *.inf -ErrorAction SilentlyContinue)){
        Run dism.exe @('/Image:W:\','/Add-Driver',"/Driver:W:\Deployr\Drivers\$dir",'/Recurse')
    }
}
Set-OfflineOobe 'W:\Windows' $offline
Copy-Item X:\finish.ps1,X:\profile.json W:\Deployr
Remove-Item install.wim,drivers.zip,Drivers -Force -Recurse
if(Test-Path W:\Windows\System32\Recovery\Winre.wim){
    mkdir R:\Recovery\WindowsRE -Force | Out-Null
    Copy-Item W:\Windows\System32\Recovery\Winre.wim R:\Recovery\WindowsRE -Force
    Run W:\Windows\System32\reagentc.exe @('/setreimage','/path','R:\Recovery\WindowsRE','/target','W:\Windows')
}
Run reg.exe @('load','HKLM\DeployrOffline','W:\Windows\System32\config\SOFTWARE')
try {
    Run reg.exe @('add','HKLM\DeployrOffline\Microsoft\Windows\CurrentVersion\RunOnce','/v','Deployr','/t','REG_SZ','/d','powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\Deployr\finish.ps1','/f')
} finally {Run reg.exe @('unload','HKLM\DeployrOffline')}
$bc=@('W:\Windows','/s','S:','/f','UEFI')
if($p.BootEx){$bc+='/bootex'}
Run bcdboot.exe $bc
Write-Host 'Windows installed. Boot from internal disk and complete OOBE.'
Run wpeutil.exe @('Reboot')
