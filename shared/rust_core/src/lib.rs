//! VICTORIA monitoring core (Rust).
//!
//! Pure, hot-path math only: counter deltas and rolling averages over OS
//! byte counters. No OS APIs, no I/O, no allocation-heavy work per call —
//! the platform layers feed it snapshots and read speeds back.
//!
//! FFI entry points use a plain C ABI so the same core can be consumed by
//! C# (P/Invoke), Swift (C FFI) and Kotlin (JNI glue). Link it only where
//! profiling shows a win; Dart/native implementations of the same math
//! exist in the shared UI for fallback and cross-checking in tests.

/// Directional speed (Mbps) between two cumulative counter readings.
///
/// Counter resets (interface reconnect) are handled with wrapping
/// subtraction semantics on the delta: if `current < previous`, the
/// previous reading is discarded and the delta is `current` — a lower
/// bound, matching the Dart aggregator's documented behaviour.
/// Non-positive elapsed time yields 0.0 instead of dividing by zero.
pub fn delta_mbps(previous: u64, current: u64, elapsed_seconds: f64) -> f64 {
    if !(elapsed_seconds > 0.0) || !elapsed_seconds.is_finite() {
        return 0.0;
    }
    let delta = current.wrapping_sub(previous) as f64;
    // A wrapping delta larger than any plausible counter jump in the
    // sampling interval is treated as a reset (lower bound = current).
    let plausible_max_bits = elapsed_seconds * 100_000_000_000.0; // 100 Tbit/s ceiling
    let bits = if delta * 8.0 > plausible_max_bits {
        current as f64 * 8.0
    } else {
        delta * 8.0
    };
    bits / 1_000_000.0 / elapsed_seconds
}

/// Fixed-window rolling average over recent speed samples.
pub struct RollingAverage {
    window: usize,
    values: Vec<f64>,
}

impl RollingAverage {
    pub fn new(window: usize) -> Self {
        Self { window: window.max(1), values: Vec::new() }
    }

    pub fn push(&mut self, value: f64) -> f64 {
        if value.is_finite() && value >= 0.0 {
            self.values.push(value);
            if self.values.len() > self.window {
                self.values.remove(0);
            }
        }
        self.average()
    }

    pub fn average(&self) -> f64 {
        if self.values.is_empty() {
            return 0.0;
        }
        self.values.iter().sum::<f64>() / self.values.len() as f64
    }

    pub fn len(&self) -> usize {
        self.values.len()
    }

    pub fn is_empty(&self) -> bool {
        self.values.is_empty()
    }
}

/// C ABI: speed between two counter readings. See [delta_mbps].
#[no_mangle]
pub extern "C" fn victoria_delta_mbps(
    previous: u64,
    current: u64,
    elapsed_seconds: f64,
) -> f64 {
    delta_mbps(previous, current, elapsed_seconds)
}

/// C ABI: arithmetic mean of `len` samples. Null/empty yields 0.0.
#[no_mangle]
pub extern "C" fn victoria_rolling_average(values: *const f64, len: usize) -> f64 {
    if values.is_null() || len == 0 {
        return 0.0;
    }
    let mut avg = RollingAverage::new(len);
    for i in 0..len {
        // SAFETY: caller guarantees `len` valid f64s at `values` (C ABI contract).
        let v = unsafe { *values.add(i) };
        avg.push(v);
    }
    avg.average()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn delta_exact_mbps() {
        // 12_500_000 bytes in 1.0s == 100 Mbps
        assert!((delta_mbps(0, 12_500_000, 1.0) - 100.0).abs() < 1e-9);
    }

    #[test]
    fn delta_zero_or_negative_time_is_zero() {
        assert_eq!(delta_mbps(0, 1_000_000, 0.0), 0.0);
        assert_eq!(delta_mbps(0, 1_000_000, -1.0), 0.0);
        assert_eq!(delta_mbps(0, 1_000_000, f64::NAN), 0.0);
    }

    #[test]
    fn counter_reset_uses_lower_bound() {
        // Counter fell from 100M to 1.25M (reconnect): delta bits come
        // from the post-reset value only -> 10 Mbps over 1s.
        let v = delta_mbps(100_000_000, 1_250_000, 1.0);
        assert!((v - 10.0).abs() < 1e-9, "got {v}");
    }

    #[test]
    fn rolling_average_window() {
        let mut avg = RollingAverage::new(2);
        assert_eq!(avg.push(10.0), 10.0);
        assert_eq!(avg.push(20.0), 15.0);
        assert_eq!(avg.push(30.0), 25.0); // window slid: (20+30)/2
        assert_eq!(avg.len(), 2);
    }

    #[test]
    fn ffi_entry_points_match_rust_api() {
        assert!((victoria_delta_mbps(0, 12_500_000, 1.0) - 100.0).abs() < 1e-9);
        let data = [10.0_f64, 20.0, 30.0];
        assert!((victoria_rolling_average(data.as_ptr(), data.len()) - 20.0).abs() < 1e-9);
        assert_eq!(victoria_rolling_average(std::ptr::null(), 0), 0.0);
    }
}
