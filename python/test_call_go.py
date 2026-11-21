import pytest

from call_go import GoError, GoStats

DATA = [2, 4, 4, 4, 5, 5, 7, 9]


@pytest.fixture()
def go(go_bin, stats_url):
    return GoStats(binary=go_bin("calculator"), url=stats_url)


def test_process_result(go):
    res = go.via_process(DATA)
    assert (res["count"], res["mean"], res["variance"]) == (8, 5, 4)
    assert (res["min"], res["max"]) == (2, 9)


def test_process_and_http_agree(go):
    a, b = go.via_process(DATA), go.via_http(DATA)
    assert {k: a[k] for k in ("count", "mean", "variance")} == b


def test_empty_sample(go):
    assert go.via_http([])["count"] == 0
    assert go.via_process([])["count"] == 0


def test_process_bad_input(go):
    with pytest.raises(GoError, match="bad input"):
        go.via_process(["x"])


def test_http_bad_input(go):
    with pytest.raises(GoError, match="HTTP 400"):
        go.via_http(["x"])
