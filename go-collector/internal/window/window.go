// Package window реализует tumbling-window агрегацию событий
// энергопотребления.
//
// Окно фиксированной длительности (например, 10 секунд) накапливает
// события для каждого meter_id и при истечении публикует одну сводку
// с min/avg/max/sum/count.  Это уменьшает объём данных, передаваемых в
// Python-анализатор, и снижает требования к шине.
package window

import (
	"math"
	"sort"
	"sync"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/meter"
)

// Aggregate — одна агрегированная запись по окну для одного счётчика.
type Aggregate struct {
	MeterID     string    `json:"meter_id"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	Count       int       `json:"count"`
	AvgPower    float64   `json:"avg_power_kw"`
	MinPower    float64   `json:"min_power_kw"`
	MaxPower    float64   `json:"max_power_kw"`
	SumKWh      float64   `json:"sum_kwh"`
	AvgVoltage  float64   `json:"avg_voltage"`
}

type accumulator struct {
	count                          int
	minPow, maxPow                 float64
	sumPow, sumVolt                float64
	powerSeen                      bool
}

// TumblingWindow — окно фиксированной длительности.
//
// Метод Add потокобезопасен и может вызываться из произвольного числа
// горутин.  Метод Flush возвращает текущие агрегаты и сбрасывает состояние.
type TumblingWindow struct {
	mu       sync.Mutex
	duration time.Duration
	start    time.Time
	state    map[string]*accumulator
}

// New создаёт новое tumbling-window длительностью d, начинающееся в start.
func New(start time.Time, d time.Duration) *TumblingWindow {
	if d <= 0 {
		d = 10 * time.Second
	}
	return &TumblingWindow{
		duration: d,
		start:    start,
		state:    make(map[string]*accumulator),
	}
}

// Add добавляет событие в текущее окно.
func (w *TumblingWindow) Add(e meter.MeterEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.state[e.MeterID]
	if !ok {
		a = &accumulator{minPow: math.Inf(1), maxPow: math.Inf(-1)}
		w.state[e.MeterID] = a
	}
	a.count++
	a.sumPow += e.PowerKW
	a.sumVolt += e.Voltage
	if !a.powerSeen || e.PowerKW < a.minPow {
		a.minPow = e.PowerKW
	}
	if !a.powerSeen || e.PowerKW > a.maxPow {
		a.maxPow = e.PowerKW
	}
	a.powerSeen = true
}

// Flush возвращает агрегаты текущего окна и переводит окно на следующий
// интервал.  Записи отсортированы по meter_id для стабильности тестов и
// удобства диффа.
func (w *TumblingWindow) Flush() []Aggregate {
	w.mu.Lock()
	defer w.mu.Unlock()

	end := w.start.Add(w.duration)
	out := make([]Aggregate, 0, len(w.state))
	hours := w.duration.Hours()
	for id, a := range w.state {
		avg := a.sumPow / float64(a.count)
		out = append(out, Aggregate{
			MeterID:     id,
			WindowStart: w.start,
			WindowEnd:   end,
			Count:       a.count,
			AvgPower:    round3(avg),
			MinPower:    round3(a.minPow),
			MaxPower:    round3(a.maxPow),
			SumKWh:      round3(avg * hours),
			AvgVoltage:  round2(a.sumVolt / float64(a.count)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MeterID < out[j].MeterID })

	// сброс на следующий интервал
	w.start = end
	w.state = make(map[string]*accumulator)
	return out
}

// Start возвращает текущее начало окна (для тестов и логов).
func (w *TumblingWindow) Start() time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.start
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }
func round3(x float64) float64 { return math.Round(x*1000) / 1000 }
