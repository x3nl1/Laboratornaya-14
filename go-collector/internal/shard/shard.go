// Package shard реализует распределение счётчиков между экземплярами
// сборщика.
//
// Алгоритм: каждый meter_id отображается в шард через FNV-хеш по модулю
// общего числа шардов.  Это даёт стабильное и равномерное распределение
// без обмена состоянием — узлам достаточно знать total и свой shardID.
//
// Координация конкретно того, какой узел владеет каким shardID, выполняется
// через etcd (см. пакет coord).
package shard

import (
	"fmt"
	"hash/fnv"
)

// Assignment — назначение конкретного шарда конкретному экземпляру.
type Assignment struct {
	ShardID int
	Total   int
	Owner   string // hostname / pod-name
}

// MeterShard возвращает индекс шарда для meterID.
//
// total должен быть положительным; иначе функция возвращает 0, что
// эквивалентно отсутствию шардирования.
func MeterShard(meterID string, total int) int {
	if total <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(meterID))
	return int(h.Sum32() % uint32(total))
}

// Owns проверяет, должен ли данный шард обрабатывать meterID.
func (a Assignment) Owns(meterID string) bool {
	return MeterShard(meterID, a.Total) == a.ShardID
}

// String — компактное описание для логов.
func (a Assignment) String() string {
	return fmt.Sprintf("shard %d/%d owner=%s", a.ShardID, a.Total, a.Owner)
}
