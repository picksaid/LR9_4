"""Связь Python с Go: GoStats запускает калькулятор как процесс или ходит на HTTP-сервер.

    go build -C go/calculator -o calculator.exe .
    go run ./go/httpserver
    python python/call_go.py 3 1 4 1 5 9
"""
from __future__ import annotations

import json
import os
import subprocess
import sys
from dataclasses import dataclass, field
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen

_EXE = "calculator.exe" if sys.platform == "win32" else "calculator"
DEFAULT_BIN = Path(__file__).resolve().parent.parent / "go" / "calculator" / _EXE
DEFAULT_URL = "http://localhost:8081/stats"


class GoError(RuntimeError):
    pass


@dataclass
class GoStats:
    binary: Path = DEFAULT_BIN
    url: str = field(default_factory=lambda: os.getenv("STATS_URL", DEFAULT_URL))
    timeout: float = 10.0

    def via_process(self, numbers: list[float]) -> dict:
        proc = subprocess.run([str(self.binary)], input=json.dumps({"numbers": numbers}).encode(),
                              capture_output=True, timeout=self.timeout)
        if proc.returncode != 0:
            raise GoError(proc.stderr.decode(errors="replace").strip())
        return json.loads(proc.stdout)

    def via_http(self, numbers: list[float]) -> dict:
        req = Request(self.url, data=json.dumps({"numbers": numbers}).encode(),
                      headers={"Content-Type": "application/json"}, method="POST")
        try:
            with urlopen(req, timeout=self.timeout) as resp:
                return json.load(resp)
        except HTTPError as err:
            raise GoError(f"HTTP {err.code}: {err.read().decode(errors='replace')}") from err


if __name__ == "__main__":
    nums = [float(a) for a in sys.argv[1:]] or [1, 2, 3, 4, 5]
    go = GoStats()
    print("процесс:", go.via_process(nums))
    try:
        print("http:   ", go.via_http(nums))
    except OSError as exc:
        print("сервер недоступен:", exc)
