package core

import (
	"encoding/json"
	"errors"
	"time"

	"cert-chain/internal/crypto"
)

type Block struct {
	Index        uint64        `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	PrevHash     string        `json:"prev_hash"`
	Transactions []Transaction `json:"transactions"`
	Hash         string        `json:"hash"`
	// Commits: bukti persetujuan kampus, tidak ikut di-hash.
	Commits []Vote `json:"commits,omitempty"`
}

// Vote adalah tanda tangan commit dari satu kampus.
type Vote struct {
	Sender    int    `json:"sender"`
	View      uint64 `json:"view,omitempty"`
	Signature []byte `json:"signature"`
}

func NewBlock(index uint64, prevHash string, txs []Transaction) (Block, error) {
	b := Block{Index: index, Timestamp: time.Now().Unix(), PrevHash: prevHash, Transactions: txs}
	hash, err := b.computeHash()
	b.Hash = hash
	return b, err
}

func (b Block) computeHash() (string, error) {
	b.Hash = ""
	b.Commits = nil
	data, err := json.Marshal(b)
	if err != nil {
		return "", err
	}
	return crypto.Hash(data), nil
}

func (b Block) Validate() error {
	hash, err := b.computeHash()
	if err != nil {
		return err
	}
	if hash != b.Hash {
		return errors.New("hash block tidak cocok")
	}
	for _, tx := range b.Transactions {
		if err := tx.Validate(); err != nil {
			return err
		}
	}
	return nil
}
