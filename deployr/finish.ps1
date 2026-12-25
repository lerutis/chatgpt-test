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
