package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"cert-chain/internal/api"
	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
	"cert-chain/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	store, err := storage.Open("data/node1")
	if err != nil {
		return err
	}
	defer store.Close()

	key, err := store.Key()
	if err != nil {
		return err
	}
	pub, err := crypto.PublicKeyBytes(&key.PublicKey)
	if err != nil {
		return err
	}
	chain, err := core.NewChain([][]byte{pub})
	if err != nil {
		return err
	}
	if err := store.Restore(chain); err != nil {
		return err
	}
	chain.Save = store.SaveBlock

	server := &http.Server{Addr: "127.0.0.1:8001", Handler: api.New(chain, key)}

	// Ctrl+C: matikan server dengan rapi, lalu tutup database.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(timeout)
	}()

	log.Printf("node jalan di http://localhost:8001 (%d block)", chain.Last().Index)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	<-done
	return nil
}
