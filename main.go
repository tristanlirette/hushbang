// Hushbang redirects "!w United Nations" to Wikipedia: DuckDuckGo's !bangs,
// self-hosted.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(0) // the journal has the time
	listen := flag.String("listen", "127.0.0.1:8092", "address to listen on")
	fallback := flag.String("fallback", "https://duckduckgo.com/?q="+placeholder,
		"target of a query without a known bang; "+placeholder+" is the query")
	flag.Parse()

	b, err := loadBangs(*fallback)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              *listen,
		Handler:           newHandler(b),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("%d bangs, listening on %s", len(b.list), *listen)

	select {
	case err := <-failed:
		log.Fatal(err)
	case <-ctx.Done():
	}
	drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(drain); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		log.Fatal(err)
	}
}
