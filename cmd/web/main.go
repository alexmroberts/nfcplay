package main

import (
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type application struct {
	logger *slog.Logger
}

func main() {
	PORT := ":8000"
	addr := flag.String("addr", PORT, "HTTP network address")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := application{
		logger: logger,
	}

	log.Printf("starting server on http://localhost%s", *addr)
	srv := &http.Server{
		Addr:         *addr,
		Handler:      app.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second}
	err := srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}
