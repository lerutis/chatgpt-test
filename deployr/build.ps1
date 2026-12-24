param([switch]$Inspect)
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.Encoding]::UTF8
Set-Location $PSScriptRoot
function Run($file,[string[]]$a){
    & $file @a
    if($LASTEXITCODE){throw "$file failed ($LASTEXITCODE)"}
}
$p=Get-Content profile.json -Raw -Encoding UTF8 | ConvertFrom-Json
$iso=(Get-Item -LiteralPath (Join-Path "$PWD\ISO" $p.ISO)).FullName
$own=!(Get-DiskImage -ImagePath $iso).Attached
try {
    if($own){Mount-DiskImage -ImagePath $iso | Out-Null}
    $letter=(Get-DiskImage -ImagePath $iso | Get-Volume).DriveLetter
    $src=Get-ChildItem ($letter + ":\sources\install.*") | Where-Object Extension -in '.wim','.esd' | Select-Object -First 1
    if(!$src){throw 'No install.wim or install.esd'}
    Get-WindowsImage -ImagePath $src.FullName | Format-Table ImageIndex,ImageName
    if($Inspect){return}
    $img=Get-WindowsImage -ImagePath $src.FullName -Index $p.Index
    if($img.Architecture -ne 9 -or $img.ImageName -notlike '*Windows 11*'){throw 'Choose Windows 11 x64'}
    $kit=[Environment]::GetFolderPath('ProgramFilesX86')+'\Windows Kits\10\Assessment and Deployment Kit'
    $pe="$kit\Windows Preinstallation Environment"
    $env:WinPERoot=$pe
    $env:OSCDImgRoot="$kit\Deployment Tools\amd64\Oscdimg"
    $env:Path="$pe;$env:OSCDImgRoot;$kit\Deployment Tools\amd64\DISM;$env:Path"
    if(!(Test-Path "$pe\copype.cmd")){throw 'Install Windows ADK Deployment Tools and WinPE add-on'}
    if(!(Test-Path Boot\snponly-shim.efi) -or !(Test-Path Boot\snponly.efi)){
        Invoke-WebRequest https://github.com/ipxe/ipxe/releases/latest/download/ipxeboot.tar.gz -OutFile Data\ipxe.tgz -UseBasicParsing
        Run tar.exe @('-xzf','Data\ipxe.tgz','-C','Data')
        Copy-Item Data\ipxeboot\x86_64-sb\*.efi Boot -Force
    }
    if(!(Test-Path Data\wimboot)){
        Invoke-WebRequest https://github.com/ipxe/wimboot/releases/latest/download/wimboot -UseBasicParsing -OutFile Data\wimboot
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
    Remove-Item Data\install.wim -ErrorAction SilentlyContinue
    Run dism.exe @('/Export-Image',"/SourceImageFile:$($src.FullName)","/SourceIndex:$($p.Index)","/DestinationImageFile:$PWD\Data\install.wim",'/Compress:fast','/CheckIntegrity')
} finally {if($own){Dismount-DiskImage -ImagePath $iso | Out-Null}}
$work="$PWD\Data\pe-"+[guid]::NewGuid().ToString('N')
Run "$pe\copype.cmd" @('amd64',$work)
$mount="$work\mount"
$wim="$work\media\sources\boot.wim"
Run dism.exe @('/Mount-Image',"/ImageFile:$wim",'/Index:1',"/MountDir:$mount")
try {
    foreach($name in 'WMI','NetFX','Scripting','PowerShell','StorageWMI','DismCmdlets'){
        $oc="$pe\amd64\WinPE_OCs"
        Run dism.exe @("/Image:$mount",'/Add-Package',"/PackagePath:$oc\WinPE-$name.cab")
        $lang="$oc\en-us\WinPE-"+$name+'_en-us.cab'
        if(Test-Path $lang){Run dism.exe @("/Image:$mount",'/Add-Package',"/PackagePath:$lang")}
    }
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
    Copy-Item client.ps1,finish.ps1 $mount
    @'
@echo off
wpeinit
powershell.exe -NoProfile -ExecutionPolicy Bypass -File X:\client.ps1
echo Stopped. Type wpeutil reboot to restart.
cmd /k
'@ | Set-Content "$mount\Windows\System32\startnet.cmd" -Encoding Ascii
} catch {
    & dism.exe /Unmount-Image "/MountDir:$mount" /Discard
    throw
}
Run dism.exe @('/Unmount-Image',"/MountDir:$mount",'/Commit')
Copy-Item $wim Data\boot.wim -Force
$argsISO=@('/ISO','/F',$work,"$PWD\Data\Deployr.iso")
if($p.BootEx){$argsISO+='/bootex'}
Run "$pe\MakeWinPEMedia.cmd" $argsISO
Remove-Item $work -Recurse -Force
Copy-Item profile.json Data\ready.json -Force
Write-Output "Ready: $($img.ImageName) | Data\Deployr.iso"
