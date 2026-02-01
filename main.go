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
		logger.Info("handling /put")

		lsm.Put("1", "2")
	})

	logger.Info("mini-lsm running on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		logger.Error("setting server", "err", err)
	}
}
