$ErrorActionPreference='Stop'
$model=((Get-CimInstance Win32_ComputerSystem).Model -replace '[^a-zA-Z0-9 _-]','_').Trim()
if(!$model){throw 'Missing model'}
$dest=Join-Path $PSScriptRoot $model
New-Item $dest -ItemType Directory -Force | Out-Null
Export-WindowsDriver -Online -Destination $dest
