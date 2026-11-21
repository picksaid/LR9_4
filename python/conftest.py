import os
import shutil
import subprocess
import time
from pathlib import Path
from urllib.error import URLError
from urllib.request import urlopen

import pytest

GO_ROOT = Path(__file__).resolve().parent.parent / "go"
EXT = ".exe" if os.name == "nt" else ""
READY_WAIT_S = 10


def pytest_collection_modifyitems(config, items):
    # без Go собирать нечего — помечаю тесты пропущенными, а не упавшими
    if shutil.which("go") is None:
        skip = pytest.mark.skip(reason="go не найден в PATH")
        for item in items:
            if "go_bin" in item.fixturenames or "stats_url" in item.fixturenames:
                item.add_marker(skip)


@pytest.fixture(scope="session")
def go_bin(tmp_path_factory):
    """Собирает программу из go/<name> один раз за прогон."""
    out_dir = tmp_path_factory.mktemp("go")

    def build(name: str) -> Path:
        exe = out_dir / f"{name}{EXT}"
        if not exe.exists():
            subprocess.run(["go", "build", "-o", str(exe), "."], cwd=GO_ROOT / name, check=True)
        return exe

    return build


@pytest.fixture(scope="session")
def stats_url(go_bin):
    import socket

    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        addr = "127.0.0.1:%d" % s.getsockname()[1]
    server = subprocess.Popen([str(go_bin("httpserver")), "-addr", addr],
                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    url = f"http://{addr}/stats"
    deadline = time.monotonic() + READY_WAIT_S
    while True:
        try:
            urlopen(url, timeout=0.5)
        except URLError as err:
            # 405 на GET значит, что сервер уже слушает
            if getattr(err, "code", None) == 405:
                break
            if time.monotonic() > deadline:
                server.kill()
                pytest.fail("stats-сервер не ответил")
            time.sleep(0.1)
    yield url
    server.terminate()
    server.wait(timeout=5)
