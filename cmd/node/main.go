package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cert-chain/internal/api"
	"cert-chain/internal/consensus/pbft"
	"cert-chain/internal/core"
	"cert-chain/internal/network"
	"cert-chain/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	id := flag.Int("id", 1, "nomor kampus (1-4)")
	flag.Parse()

	data, err := os.ReadFile("configs/genesis.json")
	if err != nil {
		return err
	}
	var genesis struct {
		Validators [][]byte `json:"validators"`
	}
	if err := json.Unmarshal(data, &genesis); err != nil {
		return err
	}

	store, err := storage.Open(fmt.Sprintf("data/node%d", *id))
	if err != nil {
		return err
	}
	defer store.Close()

	key, err := store.Key()
	if err != nil {
		return err
	}
	chain, err := core.NewChain(genesis.Validators)
	if err != nil {
		return err
	}
	if err := store.Restore(chain); err != nil {
		return err
	}
	chain.Save = store.SaveBlock

	engine := pbft.New(*id, key, genesis.Validators, chain)
	host, err := network.Start(*id, key, genesis.Validators, chain, engine)
	if err != nil {
		return err
	}
	defer host.Close()

	addr := fmt.Sprintf("127.0.0.1:%d", 8000+*id)
	log.Printf("kampus %d jalan di http://%s (%d block)", *id, addr, chain.Last().Index)
	listen := addr
	if os.Getenv("CERTCHAIN_DOCKER") == "1" {
		listen = fmt.Sprintf("0.0.0.0:%d", 8000+*id)
	}
	server := &http.Server{Addr: listen, Handler: api.New(chain, engine.Submit, os.Getenv("CERTCHAIN_API_KEY"))}

	// Ctrl+C atau "docker stop": hentikan server, lalu database ditutup.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(timeout); err != nil {
			server.Close()
		}
	}()
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	<-done
	log.Printf("kampus %d berhenti dengan rapi", *id)
	return nil
}
