#!/usr/bin/env bash
# Extract the upstream daemon without installing Transmission or its service.
set -euo pipefail
stage=$1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base=https://github.com/transmission/transmission/releases/download/4.1.5
curl --fail --retry 3 -LsS "$base/transmission-4.1.5-x64.msi" -o "$tmp/release.msi"
echo "207d227441a3a2109b9ab8497465a356aaea24a2dda59774165f30995176ae29  $tmp/release.msi" | sha256sum -c -
curl --fail --retry 3 -LsS "$base/transmission-4.1.5.tar.xz" -o dist/transmission-4.1.5.tar.xz
echo "187b86e72850fad36d0cc29ec8a7e7983668c497c674c09247be881efe386105  dist/transmission-4.1.5.tar.xz" | sha256sum -c -
mkdir -p "$tmp/expanded" "$stage/engine"
msiextract -C "$tmp/expanded" "$tmp/release.msi" > "$tmp/list"
daemon=$(find "$tmp/expanded" -iname transmission-daemon.exe -type f -print -quit)
if [[ -z "$daemon" ]]; then cat "$tmp/list"; exit 1; fi
cp "$daemon" "$stage/engine/transmission-daemon.exe"
# Copy only imported DLLs that ship alongside the daemon.
python3 - "$daemon" "$stage/engine" <<'PY'
from pathlib import Path
import re, shutil, subprocess, sys
src,dst=map(Path,sys.argv[1:])
dlls={p.name.lower():p for p in src.parent.glob('*') if p.suffix.lower()=='.dll'}
pending=[src]
while pending:
    file=pending.pop()
    imports=subprocess.check_output(['objdump','-p',file],text=True,errors='replace')
    for name in re.findall(r'DLL Name: (\S+)',imports):
        dll=dlls.pop(name.lower(),None)
        if dll:
            shutil.copy(dll,dst)
            pending.append(dll)
PY
tar -xOf dist/transmission-4.1.5.tar.xz --wildcards --no-wildcards-match-slash '*/COPYING' > "$stage/engine/COPYING"
cp /usr/share/common-licenses/GPL-3 "$stage/engine/GPL-3.txt"
echo "Transmission 4.1.5 x64. Source: https://github.com/lerutis/chatgpt-test/releases/download/sund-v0.11.0/transmission-4.1.5.tar.xz" > "$stage/engine/SOURCE.txt"
