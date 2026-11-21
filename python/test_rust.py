import statistics

import pytest

numstat = pytest.importorskip("numstat", reason="соберите модуль: cd rust && maturin develop")


def test_sum_squares_small():
    assert numstat.sum_squares([1, 2, 3]) == 14
    assert numstat.sum_squares([]) == 0


def test_sum_squares_overflow_raises():
    with pytest.raises(OverflowError):
        numstat.sum_squares([3_037_000_500])


@pytest.mark.parametrize("data", [[1.0, 2.0, 3.0, 4.0, 5.0], [10.5, -3.25, 0.0, 8.0]])
def test_variance_as_statistics(data):
    assert numstat.variance(data) == pytest.approx(statistics.pvariance(data))
