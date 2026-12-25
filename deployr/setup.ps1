# Used in WinPE. No username or password is stored in the answer file.
function Select-OfflineMode([bool]$DefaultOffline) {
    $default=if($DefaultOffline){'1'}else{'2'}
    Write-Host '1. Jag har inget internet - lokalt konto'
    Write-Host '2. Windows vanliga kontoguide'
    do {
        $choice=Read-Host "Val [Enter = $default]"
        if(!$choice){$choice=$default}
    } until($choice -in '1','2')
    return ($choice -eq '1')
}
function Set-OfflineOobe([string]$WindowsPath,[bool]$Enabled) {
    if(!$Enabled){return}
    $dir=Join-Path $WindowsPath 'Panther'
    $file=Join-Path $dir 'Unattend.xml'
    if((Test-Path -LiteralPath $file) -or (Test-Path -LiteralPath (Join-Path $dir 'Unattend\Unattend.xml'))){
        throw 'Existing answer file. Use an unmodified Windows image or the standard account wizard.'
    }
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    @'
<?xml version="1.0" encoding="utf-8"?>
<unattend xmlns="urn:schemas-microsoft-com:unattend">
  <settings pass="oobeSystem">
    <component name="Microsoft-Windows-Shell-Setup" processorArchitecture="amd64" publicKeyToken="31bf3856ad364e35" language="neutral" versionScope="nonSxS">
      <OOBE>
        <HideOnlineAccountScreens>true</HideOnlineAccountScreens>
        <HideWirelessSetupInOOBE>true</HideWirelessSetupInOOBE>
      </OOBE>
    </component>
  </settings>
</unattend>
'@ | Set-Content -LiteralPath $file -Encoding UTF8
}
