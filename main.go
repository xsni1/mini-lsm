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

	lsm := OpenLSM(ctx, 12288, maxLevels, "%d.sst")

	mux := http.NewServeMux()
	registerUIRoutes(mux)
	registerAPIRoutes(mux, lsm, logger)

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
