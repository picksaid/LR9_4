//! numstat: быстрые функции над списками чисел для Python.
use pyo3::exceptions::PyOverflowError;
use pyo3::prelude::*;

/// Сумма квадратов с проверкой переполнения i64.
pub fn squares_total(xs: &[i64]) -> Option<i64> {
    let mut acc: i64 = 0;
    for &x in xs {
        acc = acc.checked_add(x.checked_mul(x)?)?;
    }
    Some(acc)
}

/// Генеральная дисперсия; пустой список — 0.
pub fn population_variance(xs: &[f64]) -> f64 {
    let n = xs.len();
    if n == 0 {
        return 0.0;
    }
    let mean = xs.iter().copied().sum::<f64>() / n as f64;
    xs.iter().map(|&x| (x - mean) * (x - mean)).sum::<f64>() / n as f64
}

#[pyfunction]
fn sum_squares(numbers: Vec<i64>) -> PyResult<i64> {
    squares_total(&numbers).ok_or_else(|| PyOverflowError::new_err("sum of squares overflows i64"))
}

#[pyfunction]
fn variance(numbers: Vec<f64>) -> f64 {
    population_variance(&numbers)
}

#[pymodule]
fn numstat(m: &Bound<'_, PyModule>) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(sum_squares, m)?)?;
    m.add_function(wrap_pyfunction!(variance, m)?)?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn squares() {
        assert_eq!(squares_total(&[]), Some(0));
        assert_eq!(squares_total(&[1, 2, 3]), Some(14));
        assert_eq!(squares_total(&[-3, 3]), Some(18));
    }

    #[test]
    fn squares_overflow() {
        assert_eq!(squares_total(&[i64::MAX]), None);
        assert_eq!(squares_total(&[3_037_000_500]), None);
    }

    #[test]
    fn variance_values() {
        assert_eq!(population_variance(&[]), 0.0);
        assert_eq!(population_variance(&[5.0; 4]), 0.0);
        assert!((population_variance(&[2.0, 4.0, 4.0, 4.0, 5.0, 5.0, 7.0, 9.0]) - 4.0).abs() < 1e-12);
    }
}
