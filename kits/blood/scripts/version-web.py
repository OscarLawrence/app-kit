"""Stamp the worker with a content-derived ID and the complete shell list."""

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

shell = ["./", *[
    "./" + path.relative_to(dist).as_posix() for path in files if path != worker
]]
worker.write_text(
    worker.read_text().replace("__BUILD__", digest.hexdigest())
    .replace("__FILES__", json.dumps(shell)),
    encoding="utf-8",
)
