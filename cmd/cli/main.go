package main

import (
	"fmt"
	"log"
	"time"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	key, err := crypto.GenerateKey()
	check(err)
	pub, err := crypto.PublicKeyBytes(&key.PublicKey)
	check(err)
	chain, err := core.NewChain([][]byte{pub})
	check(err)

	cert := crypto.Hash([]byte("Ijazah Budi, nomor acak 8F3K2"))

	send := func(t core.TxType) {
		tx := core.Transaction{Type: t, CertHash: cert, Timestamp: time.Now().Unix()}
		check(tx.Sign(key))
		last := chain.Last()
		block, err := core.NewBlock(last.Index+1, last.Hash, []core.Transaction{tx})
		check(err)
		check(chain.AddBlock(block))
	}

	fmt.Println("Sebelum terbit:", chain.Status(cert))
	send(core.TxIssue)
	fmt.Println("Setelah terbit:", chain.Status(cert))
	fmt.Println("Ijazah palsu  :", chain.Status(crypto.Hash([]byte("ijazah palsu"))))
	send(core.TxRevoke)
	fmt.Println("Setelah dicabut:", chain.Status(cert))
}