param([switch]$Inspect)
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.Encoding]::UTF8
Set-Location -LiteralPath $PSScriptRoot
$ProgressPreference='SilentlyContinue'
$stage='Start'
trap {
    Write-Host "ERROR [$stage] $($_.Exception.Message)"
    Write-Host $_.InvocationInfo.PositionMessage
    exit 1
}
function Step([string]$name){
    $script:stage=$name
    Write-Host ">> $name"
}
function Fetch($url,$dest){
    Step "Download $url"
    [Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12
    $temp="$dest.part"
    Invoke-WebRequest $url -UseBasicParsing -TimeoutSec 120 -OutFile $temp
    if((Get-Item $temp).Length -lt 4096){throw 'Incomplete download'}
    Move-Item $temp $dest -Force
}
Step 'Preflight'
$user=[Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent())
if(!$user.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Start Deployr.exe as administrator'}
if(!(Test-Path profile.json)){throw 'Choose an ISO in Deployr.exe first'}
if(!$Inspect){
    foreach($old in 'Data\ready.json','Data\build-v3.ok'){
        if(Test-Path $old){Remove-Item $old -Force}
    }
}
function Run($file,[string[]]$a){
    Write-Host "Running $file $a"
    & $file @a
    if($LASTEXITCODE -eq 3010 -and $a -contains '/Add-Package'){Write-Host 'Package pending restart'}
    elseif($LASTEXITCODE){throw "$file failed ($LASTEXITCODE)"}
}
$p=Get-Content profile.json -Raw -Encoding UTF8 | ConvertFrom-Json
$iso=(Get-Item -LiteralPath (Join-Path "$PWD\ISO" $p.ISO)).FullName
Step "Mount $iso"
$own=!(Get-DiskImage -ImagePath $iso).Attached
try {
    if($own){Mount-DiskImage -ImagePath $iso | Out-Null}
    $letter=$null
    for($i=0;$i -lt 20;$i++){
        $letter=[string](Get-DiskImage -ImagePath $iso | Get-Volume -ErrorAction SilentlyContinue | Where-Object DriveLetter | Select-Object -First 1 -ExpandProperty DriveLetter)
        if($letter -match '^[A-Za-z]$'){break}
        Start-Sleep 1
    }
    if(!$letter){throw 'ISO has no drive letter. Check automount.'}
    Step "Read Windows images on $letter" 
    $src=Get-ChildItem ($letter + ":\sources\install.*") | Where-Object Extension -in '.wim','.esd' | Select-Object -First 1
    if(!$src){throw 'No install.wim or install.esd'}
    Get-WindowsImage -ImagePath $src.FullName | Format-Table ImageIndex,ImageName | Out-String | Write-Host
    if($Inspect){return}
    $img=Get-WindowsImage -ImagePath $src.FullName -Index $p.Index
    Write-Host "Image $($img.ImageName) arch $($img.Architecture)"
    if([string]$img.Architecture -notin '9','x64','amd64' -or $img.ImageName -notlike '*Windows 11*'){throw 'Choose Windows 11 x64'}
    Step 'Locate ADK and WinPE x64'
    $kit=[Environment]::GetFolderPath('ProgramFilesX86')+'\Windows Kits\10\Assessment and Deployment Kit'
    $root=(Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows Kits\Installed Roots' -Name KitsRoot10 -ErrorAction SilentlyContinue).KitsRoot10
    if($root -and (Test-Path "$root\Assessment and Deployment Kit\Deployment Tools")){$kit=Join-Path $root 'Assessment and Deployment Kit'}
    $pe="$kit\Windows Preinstallation Environment"
    $env:WinPERoot=$pe
    $env:OSCDImgRoot="$kit\Deployment Tools\amd64\Oscdimg"
    $env:DISMRoot="$kit\Deployment Tools\amd64\DISM"
    $env:DeploymentTools="$kit\Deployment Tools"
    foreach($needed in "$env:DISMRoot\dism.exe","$env:OSCDImgRoot\oscdimg.exe","$pe\amd64\en-us\winpe.wim","$pe\MakeWinPEMedia.cmd","$pe\copype.cmd"){
        if(!(Test-Path -LiteralPath $needed)){throw "Missing $needed. Install matching ADK Deployment Tools and WinPE add-on for amd64."}
    }
    $env:Path="$pe;$env:OSCDImgRoot;$kit\Deployment Tools\amd64\DISM;$env:Path"
    if(!(Test-Path Boot\snponly-shim.efi) -or !(Test-Path Boot\snponly.efi)){
        Fetch 'https://github.com/ipxe/ipxe/releases/latest/download/ipxeboot.tar.gz' 'Data\ipxe.tgz'
        $tmp=New-Item -ItemType Directory -Path ("Data\ipxe-"+[guid]::NewGuid().ToString('N'))
        Run tar.exe @('-xzf','Data\ipxe.tgz','-C',$tmp.FullName)
        $shim=Get-ChildItem -LiteralPath $tmp.FullName -Recurse -Filter snponly-shim.efi | Where-Object {$_.Directory.Name -eq 'x86_64-sb'} | Select-Object -First 1
        if(!$shim){throw 'Missing x86_64-sb in iPXE release'}
        Copy-Item ($shim.Directory.FullName+'\*.efi') Boot -Force
        Remove-Item -LiteralPath $tmp.FullName -Recurse -Force
    }
    if(!(Test-Path Data\wimboot)){
        Fetch 'https://github.com/ipxe/wimboot/releases/latest/download/wimboot' 'Data\wimboot'
    }
    foreach($file in 'Boot\snponly-shim.efi','Boot\snponly.efi','Data\wimboot'){
        if((Get-Item $file).Length -lt 4096){throw "Missing boot file $file"}
    }
    $url="http://$($p.IP):8788"
    @"
#!ipxe
dhcp
kernel $url/wimboot
initrd $url/boot.wim boot.wim
boot
"@ | Set-Content Boot\autoexec.ipxe -Encoding Ascii
    Step 'Export selected image'
    if(Test-Path Data\install.wim){Remove-Item Data\install.wim -Force}
    Run dism.exe @('/Export-Image',"/SourceImageFile:$($src.FullName)","/SourceIndex:$($p.Index)","/DestinationImageFile:$PWD\Data\install.wim",'/Compress:fast','/CheckIntegrity')
} finally {if($own){Dismount-DiskImage -ImagePath $iso | Out-Null}}
. "$PSScriptRoot\patches.ps1"
Add-OfflinePatches $PSScriptRoot $p.Patches
Step 'Copy WinPE'
# Let the installed ADK initialize its own version-specific tool paths.
$env:DEPLOYR_ADK="$kit\Deployment Tools\DandISetEnv.bat"
if(!(Test-Path -LiteralPath $env:DEPLOYR_ADK)){throw "Missing $env:DEPLOYR_ADK"}
$env:DEPLOYR_PE=$pe
$env:DEPLOYR_ISO="$PWD\Data\Deployr.iso"
$env:DEPLOYR_BOOTEX=if($p.BootEx){'/bootex'}else{''}
@'
@echo off
setlocal
call "%DEPLOYR_ADK%"
if /i "%~1"=="copy" goto copy
call "%DEPLOYR_PE%\MakeWinPEMedia.cmd" /ISO /F "%DEPLOYR_WORK%" "%DEPLOYR_ISO%" %DEPLOYR_BOOTEX%
exit /b %errorlevel%
:copy
call "%DEPLOYR_PE%\copype.cmd" amd64 "%DEPLOYR_WORK%"
exit /b %errorlevel%
'@ | Set-Content Data\media.cmd -Encoding Ascii
$work="$PWD\Data\pe-"+[guid]::NewGuid().ToString('N')
$env:DEPLOYR_WORK=$work
Run $env:ComSpec @('/d','/c','Data\media.cmd','copy')
$mount="$work\mount"
$wim="$work\media\sources\boot.wim"
Step 'Mount boot.wim'
Run dism.exe @('/Mount-Image',"/ImageFile:$wim",'/Index:1',"/MountDir:$mount")
try {
    foreach($name in 'WMI','NetFX','Scripting','PowerShell','StorageWMI','DismCmdlets'){
        Step "Add WinPE-$name"
        $oc="$pe\amd64\WinPE_OCs"
        Run dism.exe @("/Image:$mount",'/Add-Package',"/PackagePath:$oc\WinPE-$name.cab")
        $lang="$oc\en-us\WinPE-"+$name+'_en-us.cab'
        if(Test-Path $lang){Run dism.exe @("/Image:$mount",'/Add-Package',"/PackagePath:$lang")}
    }
    Step "Drivers and SHA256 checksums"
    if(Get-ChildItem Drivers\WinPE -Recurse -Filter *.inf){
        Run dism.exe @("/Image:$mount",'/Add-Driver',"/Driver:$PWD\Drivers\WinPE",'/Recurse')
    }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    Remove-Item Data\drivers.zip -ErrorAction SilentlyContinue
    [IO.Compression.ZipFile]::CreateFromDirectory("$PWD\Drivers","$PWD\Data\drivers.zip")
    $p | Add-Member NoteProperty Edition $img.ImageName
    $p | Add-Member NoteProperty ImageHash (Get-FileHash Data\install.wim).Hash
    $p | Add-Member NoteProperty DriverHash (Get-FileHash Data\drivers.zip).Hash
    $p | ConvertTo-Json | Set-Content "$mount\profile.json" -Encoding UTF8
    Copy-Item client.ps1,finish.ps1,setup.ps1 $mount
    @'
@echo off
wpeinit
powershell.exe -NoProfile -ExecutionPolicy Bypass -File X:\client.ps1
echo Stopped. Type wpeutil reboot to restart.
cmd /k
'@ | Set-Content "$mount\Windows\System32\startnet.cmd" -Encoding Ascii
    Step 'Commit boot.wim'
    Run dism.exe @('/Unmount-Image',"/MountDir:$mount",'/Commit')
} catch {
    & dism.exe /Unmount-Image "/MountDir:$mount" /Discard
    throw
}
Step 'Create recovery ISO'
Copy-Item $wim Data\boot.wim -Force
Run $env:ComSpec @('/d','/c','Data\media.cmd','iso')
Remove-Item $work -Recurse -Force
Set-Content Data\build-v3.ok '0.3' -Encoding Ascii
Copy-Item profile.json Data\ready.json -Force
Write-Output "Ready: $($img.ImageName) | Data\Deployr.iso"
