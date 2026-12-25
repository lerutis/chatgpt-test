# Progress fields are integers so that PowerShell culture does not affect parsing.
function Send-ProgressLine($meter,[bool]$force) {
    $ms=$meter.Watch.ElapsedMilliseconds
    if($force -or $ms-$meter.Last -ge 1000){
        $meter.Last=$ms
        Write-Host "PROGRESS $($meter.Done) $($meter.Total) $($meter.Files) $($meter.Count) $ms"
    }
}
function New-Meter([long]$bytes,[long]$count) {
    return @{Done=0L;Total=$bytes;Files=0L;Count=$count;Watch=[Diagnostics.Stopwatch]::StartNew();Last=0L}
}
function New-DriverZip([string]$root,[string]$destination){
    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    Step 'Index drivers'
    $src=Get-Item -LiteralPath $root
    $items=@(Get-ChildItem -LiteralPath $root -File -Force -Recurse)
    $size=0L
    foreach($item in $items){$size+=$item.Length}
    Step 'Pack drivers.zip'
    $m=New-Meter $size $items.Count
    Send-ProgressLine $m $true
    $buffer=New-Object byte[] 1048576
    $part="$destination.part"
    if(Test-Path -LiteralPath $part){Remove-Item -LiteralPath $part -Force}
    try {
        $zip=[IO.Compression.ZipFile]::Open($part,[IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach($item in $items){
                $name=$item.FullName.Substring($src.FullName.Length+1).Replace('\','/')
                $entry=$zip.CreateEntry($name,[IO.Compression.CompressionLevel]::Fastest)
                $inputFile=$item.OpenRead()
                try {
                    $outputFile=$entry.Open()
                    try {
                        while(($n=$inputFile.Read($buffer,0,$buffer.Length)) -gt 0){
                            $outputFile.Write($buffer,0,$n)
                            $m.Done+=$n
                            Send-ProgressLine $m $false
                        }
                    } finally {$outputFile.Dispose()}
                } finally {$inputFile.Dispose()}
                $m.Files++
                Send-ProgressLine $m $false
            }
        } finally {$zip.Dispose()}
        if($m.Done -ne $size){throw 'Driver files changed during build'}
        Move-Item -LiteralPath $part -Destination $destination -Force
        Send-ProgressLine $m $true
    } finally {if(Test-Path -LiteralPath $part){Remove-Item -LiteralPath $part -Force}}
}
function Get-ProgressHash([string]$path){
    $file=Get-Item -LiteralPath $path
    Step "SHA256 $($file.Name)"
    $m=New-Meter $file.Length 0
    Send-ProgressLine $m $true
    $buffer=New-Object byte[] 1048576
    $sha=[Security.Cryptography.SHA256]::Create()
    try {
        $stream=$file.OpenRead()
        try {
            while(($n=$stream.Read($buffer,0,$buffer.Length)) -gt 0){
                [void]$sha.TransformBlock($buffer,0,$n,$buffer,0)
                $m.Done+=$n
                Send-ProgressLine $m $false
            }
            [void]$sha.TransformFinalBlock($buffer,0,0)
            Send-ProgressLine $m $true
            return [BitConverter]::ToString($sha.Hash).Replace('-','')
        } finally {$stream.Dispose()}
    } finally {$sha.Dispose()}
}
