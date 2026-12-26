# Windows CI only. No driver redistribution and no partition operations.
function New-LoadFixture {
    if($env:GITHUB_ACTIONS -ne 'true'){throw 'Temporary CI machine required'}
    $cab="$env:RUNNER_TEMP\WinPE11.cab"
    Invoke-WebRequest 'https://downloads.dell.com/FOLDER15124725M/1/WinPE11.0-Drivers-A11-KHF4P.cab' -OutFile $cab -UseBasicParsing -TimeoutSec 180
    & expand.exe $cab '-F:*' "$PWD\Drivers\WinPE" | Out-Null
    if($LASTEXITCODE){throw 'Cabinet expansion failed'}
    $inf=@(Get-ChildItem Drivers\WinPE -Recurse -Filter *.inf)
    Write-Host "WinPE driver INF count: $($inf.Count)"
    if(!$inf.Count){throw 'WinPE drivers missing'}
    $chunk=New-Object byte[] 1048576
    $random=[Random]::new(5410)
    $random.NextBytes($chunk)
    $hashes=@{}
    foreach($model in 'Model A','Model B'){
        $dir=New-Item -ItemType Directory -Path "Drivers\$model\drivers with spaces" -Force
        foreach($num in 1..68){
            $rel="$model\drivers with spaces\test-$num.bin"
            $file="$PWD\Drivers\$rel"
            $f=[IO.File]::Create($file)
            try {
                $chunk[0]=$num
                for($i=0;$i -lt 32;$i++){$f.Write($chunk,0,$chunk.Length)}
            } finally {$f.Dispose()}
            $hashes[$rel]=(Get-FileHash $file).Hash
        }
    }
    return $hashes
}
function Test-LoadFixture($hashes){
    $zip=Get-Item Data\drivers.zip
    Write-Host "ZIP bytes: $($zip.Length)"
    if($zip.Length -le 4GB -or $hashes.Count -ne 136){throw 'Not a ZIP64 test'}
    if(Test-Path Data\drivers.zip.part){throw 'Unfinished archive'}
    foreach($rel in $hashes.Keys){Remove-Item -LiteralPath "$PWD\Drivers\$rel"}
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory($zip.FullName,"$PWD\Extracted")
    foreach($rel in $hashes.Keys){
        if((Get-FileHash -LiteralPath "$PWD\Extracted\$rel").Hash -ne $hashes[$rel]){throw "Corrupt $rel"}
    }
    Write-Host 'PASS ZIP64 extraction and 136 SHA256 comparisons'
}
