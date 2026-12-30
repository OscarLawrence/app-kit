"""Stamp the worker with a content-derived ID and the digests of the complete shell."""

from base64 import b64encode
from hashlib import sha256
import json
from pathlib import Path


dist = Path("dist")
worker = dist / "sw.js"
files = sorted(path for path in dist.rglob("*") if path.is_file())
digest = sha256()
for path in files:
    name = path.relative_to(dist).as_posix().encode()
    digest.update(name + b"\0" + sha256(path.read_bytes()).digest())



def integrity(path):
    return "sha256-" + b64encode(sha256(path.read_bytes()).digest()).decode()


shell = [["./", integrity(dist / "index.html")], *[
    ["./" + path.relative_to(dist).as_posix(), integrity(path)]
    for path in files if path != worker
]]
worker.write_text(
    worker.read_text().replace("__BUILD__", digest.hexdigest())
    .replace("__FILES__", json.dumps(shell)),
    encoding="utf-8",
)
