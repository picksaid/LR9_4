"""Rust против чистого Python на 2 млн чисел.

    cd rust && maturin develop --release && cd ..
    python python/bench.py
"""
import math
import statistics
import timeit

import numstat

SIZE = 2_000_000
ROUNDS = 5


def sum_squares_py(xs):
    return sum(x * x for x in xs)


def variance_py(xs):
    return statistics.pvariance(xs)


def best(fn, data) -> float:
    return min(timeit.repeat(lambda: fn(data), number=1, repeat=ROUNDS))


def main() -> None:
    ints = list(range(1, SIZE + 1))
    floats = [i * 0.5 for i in ints]
    cases = {
        "sum_squares": (sum_squares_py, numstat.sum_squares, ints),
        "variance": (variance_py, numstat.variance, floats),
    }
    print(f"{'функция':<12} {'python, мс':>11} {'rust, мс':>9} {'быстрее':>8}")
    for name, py, rs, data in cases.items():
        assert math.isclose(py(data[:1000]), rs(data[:1000]), rel_tol=1e-9), name
        t_py, t_rs = best(py, data), best(rs, data)
        print(f"{name:<12} {t_py * 1e3:>11.1f} {t_rs * 1e3:>9.1f} {t_py / t_rs:>7.1f}x")


if __name__ == "__main__":
    main()
