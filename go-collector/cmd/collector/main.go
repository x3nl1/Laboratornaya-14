// Команда collector — распределённый сборщик данных энергопотребления.
//
// Сборщик эмулирует группу счётчиков электроэнергии, выполняет tumbling-
// window агрегацию и отправляет результаты в один или несколько стоков:
// JSONL-файл и/или NATS-тему.
//
// Распределение работы между несколькими экземплярами выполняется через
// etcd (если задан --etcd) или через статичные SHARD_ID/SHARD_TOTAL.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/meter"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/shard"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/sink"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

type config struct {
	totalMeters int
	tickEvery   time.Duration
	windowSize  time.Duration
	batchSize   int
	flushEvery  time.Duration
	output      string
	natsURL     string
	natsTopic   string
	etcdEP      string
	etcdPrefix  string
	owner       string
	runFor      time.Duration
}

func parseFlags() config {
	var c config
	flag.IntVar(&c.totalMeters, "meters", 30, "количество эмулируемых счётчиков")
	flag.DurationVar(&c.tickEvery, "tick", time.Second, "период генерации событий с одного счётчика")
	flag.DurationVar(&c.windowSize, "window", 10*time.Second, "длительность tumbling window")
	flag.IntVar(&c.batchSize, "batch", 100, "размер батча для записи в JSONL")
	flag.DurationVar(&c.flushEvery, "flush", 5*time.Second, "периодический flush JSONL-буфера")
	flag.StringVar(&c.output, "out", "data/aggregated/window.jsonl", "путь к JSONL-файлу с агрегатами")
	flag.StringVar(&c.natsURL, "nats", "", "URL NATS (пусто — не публиковать)")
	flag.StringVar(&c.natsTopic, "topic", "energy.aggregates", "NATS-тема")
	flag.StringVar(&c.etcdEP, "etcd", "", "endpoint etcd (пусто — статический шардинг через ENV)")
	flag.StringVar(&c.etcdPrefix, "etcd-prefix", "/lab14/collectors/", "префикс ключей в etcd")
	flag.StringVar(&c.owner, "owner", defaultOwner(), "уникальное имя экземпляра")
	flag.DurationVar(&c.runFor, "run-for", 0, "если > 0, остановиться через этот интервал (для smoke-тестов)")
	flag.Parse()
	return c
}

func defaultOwner() string {
	host, err := os.Hostname()
	if err != nil {
		return fmt.Sprintf("collector-%d", os.Getpid())
	}
	return fmt.Sprintf("%s-%d", host, os.Getpid())
}

func main() {
	cfg := parseFlags()
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	if err := run(cfg); err != nil {
		log.Fatalf("collector failed: %v", err)
	}
}

func run(cfg config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// 1. Координатор: etcd или статический shardEnv или одиночный режим.
	a, coord, err := bootstrapShard(ctx, cfg)
	if err != nil {
		return fmt.Errorf("shard bootstrap: %w", err)
	}
	if coord != nil {
		defer coord.Close()
	}
	log.Printf("collector started: %s, meters=%d, window=%s", a, cfg.totalMeters, cfg.windowSize)

	// 2. Стоки.
	sinks, err := buildSinks(cfg)
	if err != nil {
		return fmt.Errorf("sink build: %w", err)
	}
	multi := sink.NewMultiSink(sinks...)
	defer multi.Close()

	// 3. Tumbling-window.
	w := window.New(time.Now().UTC().Truncate(cfg.windowSize), cfg.windowSize)

	// 4. Эмуляторы для счётчиков, принадлежащих этому шарду.
	gens := buildGenerators(a, cfg.totalMeters)
	log.Printf("owns %d/%d meters", len(gens), cfg.totalMeters)

	// 5. Запуск конвейера.
	if cfg.runFor > 0 {
		var c2 context.CancelFunc
		ctx, c2 = context.WithTimeout(ctx, cfg.runFor)
		defer c2()
	}

	return runPipeline(ctx, cfg, w, gens, multi)
}

func bootstrapShard(ctx context.Context, cfg config) (shard.Assignment, shard.Coordinator, error) {
	if cfg.etcdEP != "" {
		eps := strings.Split(cfg.etcdEP, ",")
		ec, err := shard.NewEtcdCoordinator(eps, cfg.etcdPrefix, 10)
		if err != nil {
			return shard.Assignment{}, nil, err
		}
		a, err := ec.Join(ctx, cfg.owner)
		return a, ec, err
	}
	if id, total, ok := shard.ParseShardEnv(os.Getenv); ok {
		return shard.Assignment{ShardID: id, Total: total, Owner: cfg.owner}, nil, nil
	}
	// одиночный режим — все счётчики обрабатывает один процесс
	return shard.Assignment{ShardID: 0, Total: 1, Owner: cfg.owner}, nil, nil
}

func buildSinks(cfg config) ([]sink.Sink, error) {
	out := []sink.Sink{}
	if cfg.output != "" {
		s, err := sink.NewJSONLSink(filepath.Clean(cfg.output), cfg.batchSize, cfg.flushEvery)
		if err != nil {
			return nil, fmt.Errorf("jsonl sink: %w", err)
		}
		out = append(out, s)
	}
	if cfg.natsURL != "" {
		s, err := sink.NewNATSSink(cfg.natsURL, cfg.natsTopic)
		if err != nil {
			return nil, fmt.Errorf("nats sink: %w", err)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no sink configured: pass --out or --nats")
	}
	return out, nil
}

func buildGenerators(a shard.Assignment, total int) []*meter.Generator {
	gens := make([]*meter.Generator, 0, total/max(a.Total, 1))
	for i := 0; i < total; i++ {
		id := meter.FormatID(i)
		if !a.Owns(id) {
			continue
		}
		gens = append(gens, meter.NewGenerator(id, int64(i+1)))
	}
	return gens
}

func runPipeline(ctx context.Context, cfg config, w *window.TumblingWindow, gens []*meter.Generator, out sink.Sink) error {
	flush := time.NewTicker(cfg.windowSize)
	defer flush.Stop()
	tick := time.NewTicker(cfg.tickEvery)
	defer tick.Stop()

	var wg sync.WaitGroup
	for {
		select {
		case <-ctx.Done():
			// финальный flush — не теряем последний батч.
			wg.Wait()
			final := w.Flush()
			if len(final) > 0 {
				if err := out.Write(final); err != nil {
					log.Printf("final flush: %v", err)
				}
			}
			log.Printf("collector stopped: %v", ctx.Err())
			return nil
		case t := <-tick.C:
			now := t.UTC()
			for _, g := range gens {
				w.Add(g.Next(now))
			}
		case <-flush.C:
			batch := w.Flush()
			if len(batch) == 0 {
				continue
			}
			wg.Add(1)
			go func(b []window.Aggregate) {
				defer wg.Done()
				if err := out.Write(b); err != nil {
					log.Printf("write: %v", err)
				}
			}(batch)
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
