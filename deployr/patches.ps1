function Add-OfflinePatches([string]$Root,[string[]]$Names) {
    if(!$Names.Count){return}
    $packages=foreach($name in $Names){
        if($name -notmatch '^[a-zA-Z0-9][a-zA-Z0-9._ -]*\.msu$'){throw 'Invalid MSU filename'}
        $entry=Get-Item -LiteralPath "$Root\Patches\$name"
        if($entry.PSIsContainer -or ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw 'Invalid package'}
        $entry.FullName
    }
    $mount=New-Item -ItemType Directory -Path ("$Root\Data\updates-"+[guid]::NewGuid().ToString('N'))
    $path=$mount.FullName
    $mounted=$false
    try {
        Step 'Mount install.wim for offline servicing'
        Run dism.exe @('/Mount-Image',"/ImageFile:$Root\Data\install.wim",'/Index:1',"/MountDir:$path")
        $mounted=$true
        foreach($pkg in $packages){
            Step "Apply $pkg"
            Run dism.exe @("/Image:$path",'/Add-Package',"/PackagePath:$pkg",'/NoRestart')
        }
        Step 'Commit patched install.wim'
        Run dism.exe @('/Unmount-Image',"/MountDir:$path",'/Commit')
        $mounted=$false
    } finally {
        if($mounted){Run dism.exe @('/Unmount-Image',"/MountDir:$path",'/Discard')}
        [IO.Directory]::Delete($path,$false)
    }
}
