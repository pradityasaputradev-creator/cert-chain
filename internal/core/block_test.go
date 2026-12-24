package core

import (
	"testing"

	"cert-chain/internal/crypto"
)

func TestBlockValidate(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	tx := Transaction{Type: TxIssue, CertHash: crypto.Hash([]byte("ijazah.pdf")), Timestamp: 1}
	if err := tx.Sign(key); err != nil {
		t.Fatal(err)
	}
	b, err := NewBlock(1, "genesis", []Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(); err != nil {
		t.Fatalf("block asli harus valid: %v", err)
	}

	b.Transactions[0].CertHash = crypto.Hash([]byte("palsu.pdf"))
	if b.Validate() == nil {
		t.Fatal("block yang diubah harus ditolak")
	}
	if b.Transactions[0].Validate() == nil {
		t.Fatal("transaksi yang diubah harus ditolak")
	}
}
