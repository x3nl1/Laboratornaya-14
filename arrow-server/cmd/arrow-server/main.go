// Команда arrow-server отдаёт агрегаты энергопотребления в формате
// Apache Arrow IPC stream через HTTP.
//
// Сервер читает JSONL-файл, генерируемый go-collector'ом, и превращает
// его в один RecordBatch.  Это значит, что Python-клиент (см.
// python-analyzer/arrow_client.py) делает один HTTP-запрос и сразу
// получает готовый DataFrame через pyarrow без построчного JSON-парсинга.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/x3nl1/laboratornaya-14/arrow-server/internal/arrowio"
)

type config struct {
	addr   string
	source string
}

func parseFlags() config {
	var c config
	flag.StringVar(&c.addr, "addr", ":8080", "адрес HTTP-сервера")
	flag.StringVar(&c.source, "source", "../data/aggregated/window.jsonl",
		"путь к JSONL-файлу с агрегатами")
	flag.Parse()
	return c
}

func main() {
	cfg := parseFlags()
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/aggregates.arrow", handleArrow(cfg.source))
	mux.HandleFunc("/aggregates.json", handleJSON(cfg.source))

	srv := &http.Server{Addr: cfg.addr, Handler: mux}
	log.Printf("arrow-server listening on %s, source=%s", cfg.addr, cfg.source)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// handleArrow читает JSONL и возвращает Arrow IPC stream.
//
// Отдельная функция-обёртка нужна, чтобы closure захватывала путь к источнику.
func handleArrow(source string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(source)
		if err != nil {
			httpError(w, http.StatusNotFound, "source unavailable: "+err.Error())
			return
		}
		defer f.Close()

		aggs, err := arrowio.DecodeJSONL(f)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "decode: "+err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/vnd.apache.arrow.stream")
		w.WriteHeader(http.StatusOK)
		if err := arrowio.WriteIPC(w, aggs); err != nil {
			log.Printf("ipc write to %s failed: %v", r.RemoteAddr, err)
		}
	}
}

// handleJSON отдаёт тот же источник как-есть (для бенчмарков).
func handleJSON(source string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		f, err := os.Open(source)
		if err != nil {
			httpError(w, http.StatusNotFound, "source unavailable: "+err.Error())
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/x-jsonlines")
		w.WriteHeader(http.StatusOK)
		// потоковая копия без буфера — экономит память на больших файлах
		buf := make([]byte, 32*1024)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}
}

func httpError(w http.ResponseWriter, status int, msg string) {
	http.Error(w, msg, status)
}
