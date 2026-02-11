package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// sprawdzic to
// https://github.com/jimmy-bro/mini-lsm/blob/master/pkg/utils/mempool.go#L16
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	loglevel := slog.LevelInfo
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: loglevel}))

	lsm := NewLSM(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("handling /put request")

		query := r.URL.Query()
		key := query.Get("key")
		val := query.Get("value")

		if key == "" || val == "" {
			w.WriteHeader(400)
			return
		}

		lsm.Put(key, val)
	})

	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("handling /get request")

		query := r.URL.Query()
		key := query.Get("key")

		if key == "" {
			w.WriteHeader(400)
			return
		}

		val, found := lsm.Get(key)
		if !found {
			w.WriteHeader(404)
			return
		}

		w.Write([]byte(val))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		logger.Info("mini-lsm running on :8080...")
		if err := server.ListenAndServe(); err != nil {
			logger.Error("setting server", "err", err)
		}
	}()

	<-ctx.Done()

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Println("shutdown server err: ", err)
	}
}
