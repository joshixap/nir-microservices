package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/joshixap/nir-microservices/internal/model"
)

// передаём отмену запроса вызываемому сервису
func post(ctx context.Context, url string, input, output any) error {
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(output)
}

// принимаем ровно один документ и проверяем имена полей
func read(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return false
	}
	return true
}

// возвращаем ответ в формате JSON
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// один воркер обслуживает один вызов за раз
func worker(speed int) http.Handler {
	mux := http.NewServeMux()
	slot := make(chan struct{}, 1)
	mux.HandleFunc("POST /speed", func(w http.ResponseWriter, r *http.Request) { reply(w, speed) })
	mux.HandleFunc("POST /work", func(w http.ResponseWriter, r *http.Request) {
		var work int
		if !read(w, r, &work) {
			return
		}
		if work < 1 || work > 1000 {
			http.Error(w, "invalid work", 400)
			return
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			http.Error(w, "busy", 409)
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Duration(work) * time.Millisecond / time.Duration(speed)):
			reply(w, true)
		}
	})
	return mux
}

// планировщик видит только готовые узлы и текущее состояние машин
func scheduler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /schedule", func(w http.ResponseWriter, r *http.Request) {
		var f Front
		if read(w, r, &f) {
			reply(w, schedule(f))
		}
	})
	return mux
}

// разделяем прогоны, чтобы они не конкурировали за одни и те же машины
func api(c cluster) http.Handler {
	mux := http.NewServeMux()
	slot := make(chan struct{}, 1)
	mux.HandleFunc("POST /run", func(w http.ResponseWriter, r *http.Request) {
		var t model.Task
		if !read(w, r, &t) {
			return
		}
		if err := t.Validate(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			http.Error(w, "busy", 409)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		result, err := c.execute(ctx, t)
		if err != nil {
			log.Print(err)
			http.Error(w, "run failed", 502)
			return
		}
		reply(w, result)
	})
	return mux
}

func main() {
	role := flag.String("role", "api", "api, scheduler, worker")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	speed := flag.Int("speed", 1, "relative worker speed")
	sched := flag.String("scheduler", "http://127.0.0.1:8081", "scheduler URL")
	workers := flag.String("workers", "http://127.0.0.1:8082,http://127.0.0.1:8083", "worker URLs")
	flag.Parse()
	var handler http.Handler
	switch *role {
	case "worker":
		if *speed < 1 || *speed > 100 {
			log.Fatal("speed must be 1..100")
		}
		handler = worker(*speed)
	case "scheduler":
		handler = scheduler()
	case "api":
		handler = api(cluster{*sched, strings.Split(*workers, ",")})
	default:
		log.Fatal("unknown role")
	}
	server := http.Server{Addr: *addr, Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 95 * time.Second}
	log.Fatal(server.ListenAndServe())
}
