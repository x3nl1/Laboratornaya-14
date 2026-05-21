//! Интеграционные тесты — проверяют публичный API крейта.
//!
//! Файлы в tests/ компилируются как отдельные крейты, поэтому импорт идёт
//! через имя пакета.  Это работает только если в Cargo.toml указано
//! `crate-type = ["cdylib", "rlib"]`.

use energy_validator::{
    validate_event_impl, validate_meter_id_impl, validate_power_impl, validate_voltage_impl,
    POWER_MAX, VOLTAGE_MAX, VOLTAGE_MIN,
};

#[test]
fn smoke_typical_event_passes() {
    assert!(validate_event_impl("METER-0042", 220.0, 3.5).is_ok());
}

#[test]
fn batch_simulating_collector_output() {
    // Генерируем 100 валидных + 1 невалидный (низкое напряжение).
    let mut errs = 0;
    for i in 0..100 {
        let id = format!("METER-{:04}", i);
        if validate_meter_id_impl(&id).is_err() {
            errs += 1;
        }
        if validate_voltage_impl(220.0).is_err() {
            errs += 1;
        }
        if validate_power_impl(5.0).is_err() {
            errs += 1;
        }
    }
    assert_eq!(errs, 0, "all 100 typical events must be valid");

    assert!(validate_voltage_impl(VOLTAGE_MIN - 0.1).is_err());
    assert!(validate_voltage_impl(VOLTAGE_MAX + 0.1).is_err());
    assert!(validate_power_impl(POWER_MAX + 0.1).is_err());
}
