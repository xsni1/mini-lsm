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
	maxLevels := 4

	lsm := NewLSM(ctx, 12288, maxLevels)

	mux := http.NewServeMux()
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


// 1. strategia kompakcji jest przekazana jako argument programu
// 2. na podstawie tego wstrzykujemy odpowiednia strategie do lsm
// 3. dziala thread ktory co 50ms uruchamia probe kompakcji

// przed tym, musimy zrobic taska - ktory bedzie zawierac odpowiednie table
// w przypadku full compacta l0 i l1 (levels[0])

// w przypadku simple leveled, poziomy ktore trzeba zkompaktowac

// 4. w trakcie kompakcji nalezy wywolac metode na strategi ktora zwroci sstablesy ktore nalezy zmergowac
// potem apply leci znowu na specyficznej implementacji





// 5. potem z tych tablesow robimy iterator - nie do konca wiem jak
// 6. i przekazujemy do wspolnej metody ktora robiy z tego sst - w pamieci
// 7. aktualizacja stanu lsma


// task, ktory zwraca sstables itp -> compact z tym taskiem, ktory zwraca iterator


// preare na strategi, zwrwaca task - zwraca co kompaktujemy
// generyczna metoda mergujaca, moze byc wywolana w strategii, powinna przyjmowac iterator
// apply na strategi?
