// Package meter реализует эмулятор счётчика электроэнергии.
//
// Каждый MeterEvent — мгновенный снимок показаний с одного счётчика:
// напряжение, ток, активная мощность и временная метка.
//
// Модель нагрузки — суточный синусоидальный профиль с шумом, чтобы
// сгенерированные данные были визуально похожи на реальный профиль
// потребления (утренний и вечерний пики).
package meter

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// MeterEvent — событие от одного счётчика электроэнергии.
type MeterEvent struct {
	MeterID   string    `json:"meter_id"`
	Voltage   float64   `json:"voltage"`    // В
	Current   float64   `json:"current"`    // А
	PowerKW   float64   `json:"power_kw"`   // кВт активной мощности
	Timestamp time.Time `json:"timestamp"`
}

// Generator — источник эмулированных событий для одного счётчика.
type Generator struct {
	id   string
	rng  *rand.Rand
	base float64 // базовая мощность счётчика (кВт)
}

// NewGenerator создаёт детерминированный (по seed) генератор для счётчика.
// id ожидается в формате METER-XXXX.
func NewGenerator(id string, seed int64) *Generator {
	return &Generator{
		id:   id,
		rng:  rand.New(rand.NewSource(seed)),
		base: 3.0 + float64(int(seed%5)), // 3..7 кВт
	}
}

// FormatID формирует канонический id вида METER-0042.
func FormatID(n int) string {
	return fmt.Sprintf("METER-%04d", n)
}

// Next возвращает следующее событие для момента времени t.
//
// Профиль мощности: суточный синус с двумя пиками (утром и вечером)
// плюс гауссов шум.  Напряжение и ток — небольшие отклонения от
// номинальных значений; ток восстанавливается так, чтобы P = U·I·cosφ
// при cosφ≈1.
func (g *Generator) Next(t time.Time) MeterEvent {
	hour := float64(t.Hour()) + float64(t.Minute())/60.0
	// два пика: 8:00 и 19:00
	morning := math.Exp(-math.Pow((hour-8.0)/2.5, 2))
	evening := math.Exp(-math.Pow((hour-19.0)/2.5, 2))
	loadFactor := 0.4 + 0.6*(morning+evening)
	power := g.base*loadFactor + g.rng.NormFloat64()*0.2
	if power < 0 {
		power = 0
	}

	voltage := 220.0 + g.rng.NormFloat64()*3.0 // ±3В
	current := (power * 1000) / voltage        // P = U·I

	return MeterEvent{
		MeterID:   g.id,
		Voltage:   round2(voltage),
		Current:   round2(current),
		PowerKW:   round3(power),
		Timestamp: t.UTC(),
	}
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }
func round3(x float64) float64 { return math.Round(x*1000) / 1000 }
