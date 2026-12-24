package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"cert-chain/internal/crypto"
	"cert-chain/internal/storage"
)

type Genesis struct {
	Validators [][]byte `json:"validators"`
}

func publicKey(dir string) ([]byte, error) {
	store, err := storage.Open(dir)
	if err != nil {
		return nil, err
	}
	defer store.Close()

	key, err := store.Key() // dibuat kalau belum ada
	if err != nil {
		return nil, err
	}
	return crypto.PublicKeyBytes(&key.PublicKey)
}

func main() {
	var genesis Genesis
	for i := 1; i <= 4; i++ {
		pub, err := publicKey(fmt.Sprintf("data/node%d", i))
		if err != nil {
			log.Fatal(err)
		}
		genesis.Validators = append(genesis.Validators, pub)
		fmt.Printf("kampus %d terdaftar\n", i)
	}

	data, err := json.MarshalIndent(genesis, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("configs/genesis.json", data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("configs/genesis.json dibuat")
}
