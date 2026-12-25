$ErrorActionPreference='Stop'
$p=Get-Content "$PSScriptRoot\profile.json" -Raw | ConvertFrom-Json
Start-Transcript "$env:TEMP\Deployr.log" -Append
try {
    $key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced'
    if(!(Test-Path $key)){New-Item $key -Force | Out-Null}
    if($p.Extensions){Set-ItemProperty $key HideFileExt 0 -Type DWord}
    if($p.Left){Set-ItemProperty $key TaskbarAl 0 -Type DWord}
    if($p.Dark){
        $k='HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize'
        if(!(Test-Path $k)){New-Item $k -Force | Out-Null}
        foreach($n in 'AppsUseLightTheme','SystemUsesLightTheme'){Set-ItemProperty $k $n 0 -Type DWord}
    }
    function Set-Preference($path,$name,[int]$value){
        if(!(Test-Path $path)){New-Item -Path $path -Force | Out-Null}
        New-ItemProperty -Path $path -Name $name -PropertyType DWord -Value $value -Force | Out-Null
    }
    $win='HKCU:\Software\Microsoft\Windows\CurrentVersion'
    if($p.ThisPC){Set-Preference $key LaunchTo 1}
    if($p.Hidden){Set-Preference $key Hidden 1}
    if($p.Compact){Set-Preference $key UseCompactMode 1}
    if($p.FullPath){Set-Preference "$win\Explorer\CabinetState" FullPath 1}
    if($p.NoSearch){Set-Preference "$win\Search" SearchboxTaskbarMode 0}
    if($p.NoWidgets){Set-Preference $key TaskbarDa 0}
    if($p.NoAds){Set-Preference "$win\AdvertisingInfo" Enabled 0}
    if($p.NoTips){
        Set-Preference "$win\ContentDeliveryManager" 'SubscribedContent-338389Enabled' 0
        Set-Preference $key ShowSyncProviderNotifications 0
    }
    if($p.NoGameCapture){
        Set-Preference "$win\GameDVR" AppCaptureEnabled 0
        Set-Preference 'HKCU:\System\GameConfigStore' GameDVR_Enabled 0
    }
    if($p.Updates){Start-Process 'ms-settings:windowsupdate'}
    if($p.Apps.Count){
        for($i=0;$i -lt 30 -and !(Get-Command winget.exe -ErrorAction SilentlyContinue);$i++){Start-Sleep 3}
        if(!(Get-Command winget.exe -ErrorAction SilentlyContinue)){throw "WinGet missing. Install App Installer and run finish.ps1 again."}
        foreach($id in $p.Apps){
            if($id -notin '7zip.7zip','VideoLAN.VLC','Google.Chrome','Mozilla.Firefox','Valve.Steam','Discord.Discord','Microsoft.PowerToys','Notepad++.Notepad++'){throw 'Unknown package'}
            & winget.exe install --id $id --exact --source winget --silent --accept-source-agreements --accept-package-agreements
            if($LASTEXITCODE){Write-Warning "$id returned $LASTEXITCODE"}
        }
    }
    Get-CimInstance Win32_PnPEntity | Where-Object ConfigManagerErrorCode -ne 0 | Format-Table Name,ConfigManagerErrorCode
} finally { Stop-Transcript }
