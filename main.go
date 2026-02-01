package main

import (
	"log/slog"
	"net/http"
	"os"
)

func main() {
	loglevel := slog.LevelInfo
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: loglevel}))

	lsm := NewLSM()

	http.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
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

	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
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
		w.WriteHeader(200)
	})

	logger.Info("mini-lsm running on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		logger.Error("setting server", "err", err)
	}
}
