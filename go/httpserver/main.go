package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	fallbackAddr = ":8081"
	maxNumbers   = 1_000_000
)

func listenAddr() string {
	if a := os.Getenv("ADDR"); a != "" {
		return a
	}
	return fallbackAddr
}

func main() {
	addr := flag.String("addr", listenAddr(), "адрес сервера (или переменная ADDR)")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("/stats", statsHandler{maxItems: maxNumbers})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Printf("stats-server на %s", *addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
