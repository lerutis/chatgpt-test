"""Integration check for an isolated GitHub Windows runner only."""
import base64
import hashlib
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import threading
import winreg
import zipfile
from http.server import BaseHTTPRequestHandler, HTTPServer

if os.environ.get("GITHUB_ACTIONS") != "true" or os.environ.get("SUND_RUNNER") != "github-hosted":
    raise SystemExit("Run only on an ephemeral GitHub-hosted Windows runner")

key = secrets.token_urlsafe(32)
received = []

class Inbox(BaseHTTPRequestHandler):
    def do_GET(self):
        assert self.path == "/open"
        self.send_response(200)
        self.end_headers()
        self.wfile.write(hashlib.sha256(key.encode()).hexdigest().encode())

    def do_POST(self):
        assert self.path == "/open" and self.headers.get("X-Sund-Import") == key
        received.append(json.loads(self.rfile.read(int(self.headers["Content-Length"]))))
        self.send_response(204)
        self.end_headers()

def reg_value(path, name=""):
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Software\\Classes\\" + path) as handle:
        return winreg.QueryValueEx(handle, name)[0]

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp) / "Sund test"
    with zipfile.ZipFile("dist/Sund-0.15-Windows-x64.zip") as archive:
        archive.extractall(root)
    for filename in ("manifest.json", "worker.js", "sources.js", "popup.html", "popup.js"):
        assert (root / "connect" / filename).is_file()
    exe = root / "Sund.exe"
    sample = root / "Blå fågel 2026.torrent"
    sample.write_bytes(b"d4:infod6:lengthi1e4:name4:test12:piece lengthi16384e6:pieces20:12345678901234567890ee")
    profile = root / "profile"
    (profile / "Sund").mkdir(parents=True)
    (profile / "Sund" / "import.key").write_text(key, encoding="ascii")
    env = dict(os.environ, APPDATA=str(profile))
    with HTTPServer(("127.0.0.1",9284), Inbox) as server:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        subprocess.run([exe, "--register-open"], env=env, check=True, timeout=20)
        try:
            assert reg_value(r".torrent\OpenWithProgids", "Sund.Torrent") == ""
            command = reg_value(r"Sund.Torrent\shell\open\command")
            assert command == f'"{exe}" "%1"'
            subprocess.run(command.replace("%1",str(sample)), env=env, check=True, timeout=30)
            assert len(received)==1 and received[0]["Name"]==sample.name
            assert base64.b64decode(received[0]["Value"])==sample.read_bytes()
            print("Windows registration, quoted paths and torrent handoff passed")
        finally:
            subprocess.run([exe, "--remove-open"], env=env, check=True, timeout=20)
            server.shutdown()

# Exercise a real WebView2 controller and the browser-to-Sund message channel.
# This uses an empty in-memory document. No live tracker or account is used.
    subprocess.run([exe, "--site-smoke"], env=env, check=True, timeout=55)
    print("WebView2 process, window and message passed")
    subprocess.run([exe, "--engine-smoke"], env=env, check=True, timeout=85)
    print("Separate engine, paused torrent, shutdown and queue restart passed")
