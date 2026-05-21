//! Валидатор данных энергопотребления для лаб 14.
//!
//! Предоставляет три уровня валидации:
//!
//! * `validate_meter_id` — формат идентификатора счётчика (`METER-XXXX`).
//! * `validate_voltage`  — допустимый диапазон напряжения (180..=260 В).
//! * `validate_power_kw` — допустимый диапазон активной мощности (0..=50 кВт).
//!
//! Каждая функция имеет два варианта:
//!
//! * `*_impl` — чистая Rust-функция (используется в `cargo test` и из других
//!   Rust-крейтов).  Возвращает `Result<(), ValidationError>`.
//! * `*` — тонкая `#[pyfunction]`-обёртка, превращающая ошибку в `Option<String>`
//!   с человекочитаемым сообщением.  Используется из Python через `PyO3`.

use once_cell::sync::Lazy;
use pyo3::prelude::*;
use regex::Regex;

/// Минимальное допустимое напряжение, В.
pub const VOLTAGE_MIN: f64 = 180.0;
/// Максимальное допустимое напряжение, В.
pub const VOLTAGE_MAX: f64 = 260.0;
/// Минимальная допустимая мощность, кВт.
pub const POWER_MIN: f64 = 0.0;
/// Максимальная допустимая мощность, кВт.
pub const POWER_MAX: f64 = 50.0;

static METER_ID_RE: Lazy<Regex> = Lazy::new(|| {
    Regex::new(r"^METER-\d{4}$").expect("compile-time regex")
});

/// Ошибки валидации.
#[derive(Debug, PartialEq, Eq)]
pub enum ValidationError {
    BadMeterId,
    BadVoltage,
    BadPower,
}

impl ValidationError {
    /// Человекочитаемое описание для логов и Python.
    pub fn message(&self) -> String {
        match self {
            ValidationError::BadMeterId => {
                "meter_id must match METER-XXXX (4 digits)".to_string()
            }
            ValidationError::BadVoltage => format!(
                "voltage must be in [{}, {}]",
                VOLTAGE_MIN, VOLTAGE_MAX
            ),
            ValidationError::BadPower => format!(
                "power_kw must be in [{}, {}]",
                POWER_MIN, POWER_MAX
            ),
        }
    }
}

/// Проверяет формат meter_id.
pub fn validate_meter_id_impl(id: &str) -> Result<(), ValidationError> {
    if METER_ID_RE.is_match(id) {
        Ok(())
    } else {
        Err(ValidationError::BadMeterId)
    }
}

/// Проверяет диапазон напряжения.
///
/// NaN и бесконечности считаются недопустимыми.
pub fn validate_voltage_impl(v: f64) -> Result<(), ValidationError> {
    if v.is_finite() && (VOLTAGE_MIN..=VOLTAGE_MAX).contains(&v) {
        Ok(())
    } else {
        Err(ValidationError::BadVoltage)
    }
}

/// Проверяет диапазон активной мощности.
pub fn validate_power_impl(p: f64) -> Result<(), ValidationError> {
    if p.is_finite() && (POWER_MIN..=POWER_MAX).contains(&p) {
        Ok(())
    } else {
        Err(ValidationError::BadPower)
    }
}

/// Композитная валидация одного события: возвращает первую ошибку или Ok.
pub fn validate_event_impl(
    meter_id: &str,
    voltage: f64,
    power_kw: f64,
) -> Result<(), ValidationError> {
    validate_meter_id_impl(meter_id)?;
    validate_voltage_impl(voltage)?;
    validate_power_impl(power_kw)?;
    Ok(())
}

// ----------- Python bindings (PyO3 0.23, Bound<> API) -----------

/// Python-обёртка: возвращает None если валидно, иначе сообщение об ошибке.
#[pyfunction]
fn validate_meter_id(id: &str) -> Option<String> {
    validate_meter_id_impl(id).err().map(|e| e.message())
}

#[pyfunction]
fn validate_voltage(v: f64) -> Option<String> {
    validate_voltage_impl(v).err().map(|e| e.message())
}

#[pyfunction]
fn validate_power_kw(p: f64) -> Option<String> {
    validate_power_impl(p).err().map(|e| e.message())
}

#[pyfunction]
fn validate_event(meter_id: &str, voltage: f64, power_kw: f64) -> Option<String> {
    validate_event_impl(meter_id, voltage, power_kw)
        .err()
        .map(|e| e.message())
}

/// Пакетная валидация: на вход список (id, voltage, power), на выходе
/// список Option<String> с ошибками — None для валидных строк.
#[pyfunction]
fn validate_batch(events: Vec<(String, f64, f64)>) -> Vec<Option<String>> {
    events
        .into_iter()
        .map(|(id, v, p)| {
            validate_event_impl(&id, v, p)
                .err()
                .map(|e| e.message())
        })
        .collect()
}

#[pymodule]
fn energy_validator(m: &Bound<'_, PyModule>) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(validate_meter_id, m)?)?;
    m.add_function(wrap_pyfunction!(validate_voltage, m)?)?;
    m.add_function(wrap_pyfunction!(validate_power_kw, m)?)?;
    m.add_function(wrap_pyfunction!(validate_event, m)?)?;
    m.add_function(wrap_pyfunction!(validate_batch, m)?)?;
    m.add("VOLTAGE_MIN", VOLTAGE_MIN)?;
    m.add("VOLTAGE_MAX", VOLTAGE_MAX)?;
    m.add("POWER_MIN", POWER_MIN)?;
    m.add("POWER_MAX", POWER_MAX)?;
    Ok(())
}

// ---------- native Rust unit tests (cargo test) ----------

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn meter_id_valid() {
        for id in ["METER-0000", "METER-0042", "METER-9999"] {
            assert!(validate_meter_id_impl(id).is_ok(), "id={id}");
        }
    }

    #[test]
    fn meter_id_invalid() {
        for id in ["meter-0001", "METER-1", "METER-12345", "M-0001", ""] {
            assert_eq!(
                validate_meter_id_impl(id),
                Err(ValidationError::BadMeterId),
                "id={id}"
            );
        }
    }

    #[test]
    fn voltage_boundaries() {
        assert!(validate_voltage_impl(180.0).is_ok());
        assert!(validate_voltage_impl(220.0).is_ok());
        assert!(validate_voltage_impl(260.0).is_ok());
        assert!(validate_voltage_impl(179.999).is_err());
        assert!(validate_voltage_impl(260.001).is_err());
        assert!(validate_voltage_impl(f64::NAN).is_err());
        assert!(validate_voltage_impl(f64::INFINITY).is_err());
    }

    #[test]
    fn power_boundaries() {
        assert!(validate_power_impl(0.0).is_ok());
        assert!(validate_power_impl(15.0).is_ok());
        assert!(validate_power_impl(50.0).is_ok());
        assert!(validate_power_impl(-0.001).is_err());
        assert!(validate_power_impl(50.001).is_err());
    }

    #[test]
    fn event_validates_all_fields() {
        assert!(validate_event_impl("METER-0001", 220.0, 5.0).is_ok());
        assert_eq!(
            validate_event_impl("bad", 220.0, 5.0),
            Err(ValidationError::BadMeterId),
        );
        assert_eq!(
            validate_event_impl("METER-0001", 100.0, 5.0),
            Err(ValidationError::BadVoltage),
        );
        assert_eq!(
            validate_event_impl("METER-0001", 220.0, 100.0),
            Err(ValidationError::BadPower),
        );
    }

    #[test]
    fn error_messages_mention_field() {
        assert!(ValidationError::BadMeterId.message().contains("meter_id"));
        assert!(ValidationError::BadVoltage.message().contains("voltage"));
        assert!(ValidationError::BadPower.message().contains("power_kw"));
    }
}
