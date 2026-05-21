// Package arrowio упаковывает агрегаты энергопотребления в Apache Arrow
// RecordBatch и сериализует их в IPC-stream.
//
// Основная причина использовать Arrow вместо JSON — нулевой парсинг на
// стороне Python (pyarrow читает байты в Polars/pandas без построчной
// декодировки), а также компактность и поддержка стрима.
package arrowio

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/apache/arrow/go/v14/arrow"
	"github.com/apache/arrow/go/v14/arrow/array"
	"github.com/apache/arrow/go/v14/arrow/ipc"
	"github.com/apache/arrow/go/v14/arrow/memory"
)

// Aggregate — копия структуры из go-collector/internal/window.Aggregate.
// Дублируется здесь, чтобы избежать циклической зависимости между
// модулями go-collector и arrow-server.
type Aggregate struct {
	MeterID     string  `json:"meter_id"`
	WindowStart string  `json:"window_start"`
	WindowEnd   string  `json:"window_end"`
	Count       int     `json:"count"`
	AvgPower    float64 `json:"avg_power_kw"`
	MinPower    float64 `json:"min_power_kw"`
	MaxPower    float64 `json:"max_power_kw"`
	SumKWh      float64 `json:"sum_kwh"`
	AvgVoltage  float64 `json:"avg_voltage"`
}

// Schema — Arrow-схема для агрегата.
//
// timestamp хранится в секундах от unix-эпохи (в исходных JSONL — RFC3339).
// Использовать timestamp[s] достаточно: окна имеют размер от секунды.
func Schema() *arrow.Schema {
	return arrow.NewSchema([]arrow.Field{
		{Name: "meter_id", Type: arrow.BinaryTypes.String},
		{Name: "window_start", Type: arrow.PrimitiveTypes.Int64},
		{Name: "window_end", Type: arrow.PrimitiveTypes.Int64},
		{Name: "count", Type: arrow.PrimitiveTypes.Int64},
		{Name: "avg_power_kw", Type: arrow.PrimitiveTypes.Float64},
		{Name: "min_power_kw", Type: arrow.PrimitiveTypes.Float64},
		{Name: "max_power_kw", Type: arrow.PrimitiveTypes.Float64},
		{Name: "sum_kwh", Type: arrow.PrimitiveTypes.Float64},
		{Name: "avg_voltage", Type: arrow.PrimitiveTypes.Float64},
	}, nil)
}

// BuildRecord строит RecordBatch из среза агрегатов.
//
// Если src пуст, возвращается пустой Record c корректной схемой.
func BuildRecord(pool memory.Allocator, src []Aggregate) (arrow.Record, error) {
	schema := Schema()
	b := array.NewRecordBuilder(pool, schema)
	defer b.Release()

	idCol := b.Field(0).(*array.StringBuilder)
	startCol := b.Field(1).(*array.Int64Builder)
	endCol := b.Field(2).(*array.Int64Builder)
	cntCol := b.Field(3).(*array.Int64Builder)
	avgCol := b.Field(4).(*array.Float64Builder)
	minCol := b.Field(5).(*array.Float64Builder)
	maxCol := b.Field(6).(*array.Float64Builder)
	sumCol := b.Field(7).(*array.Float64Builder)
	voltCol := b.Field(8).(*array.Float64Builder)

	for _, a := range src {
		startTS, err := parseUnix(a.WindowStart)
		if err != nil {
			return nil, fmt.Errorf("window_start %q: %w", a.WindowStart, err)
		}
		endTS, err := parseUnix(a.WindowEnd)
		if err != nil {
			return nil, fmt.Errorf("window_end %q: %w", a.WindowEnd, err)
		}
		idCol.Append(a.MeterID)
		startCol.Append(startTS)
		endCol.Append(endTS)
		cntCol.Append(int64(a.Count))
		avgCol.Append(a.AvgPower)
		minCol.Append(a.MinPower)
		maxCol.Append(a.MaxPower)
		sumCol.Append(a.SumKWh)
		voltCol.Append(a.AvgVoltage)
	}

	return b.NewRecord(), nil
}

// WriteIPC сериализует агрегаты в Arrow IPC stream.
func WriteIPC(w io.Writer, src []Aggregate) error {
	pool := memory.NewGoAllocator()
	rec, err := BuildRecord(pool, src)
	if err != nil {
		return err
	}
	defer rec.Release()

	writer := ipc.NewWriter(w, ipc.WithSchema(rec.Schema()))
	defer writer.Close()

	if err := writer.Write(rec); err != nil {
		return fmt.Errorf("ipc write: %w", err)
	}
	return nil
}

// DecodeJSONL разбирает JSONL поток в срез агрегатов.
func DecodeJSONL(r io.Reader) ([]Aggregate, error) {
	dec := json.NewDecoder(r)
	var out []Aggregate
	for dec.More() {
		var a Aggregate
		if err := dec.Decode(&a); err != nil {
			return nil, fmt.Errorf("decode jsonl: %w", err)
		}
		out = append(out, a)
	}
	return out, nil
}

func parseUnix(s string) (int64, error) {
	t, err := parseRFC3339(s)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}
