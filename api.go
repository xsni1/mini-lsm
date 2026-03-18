package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

func registerAPIRoutes(mux *http.ServeMux, lsm *LSM, logger *slog.Logger) {
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(lsm.StateSnapshot()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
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

	mux.HandleFunc("/scan", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("handling /scan request")

		query := r.URL.Query()
		start := query.Get("start")
		end := query.Get("end")

		if start == "" || end == "" {
			w.WriteHeader(400)
			return
		}

		iter := lsm.Scan(start, end)

		for iter.IsValid() {
			fmt.Println(iter.Key(), iter.Value())

			iter.Next()
		}

		// val, found := lsm.Get(key)
		// if !found {
		// 	w.WriteHeader(404)
		// 	return
		// }

		// w.Write([]byte(val))
	})
}
