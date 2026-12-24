package storage

import (
	"testing"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

func TestRestore(t *testing.T) {
	dir := t.TempDir()
	cert := crypto.Hash([]byte("ijazah"))

	open := func() (*Store, *core.Chain) {
		s, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		key, err := s.Key()
		if err != nil {
			t.Fatal(err)
		}
		pub, err := crypto.PublicKeyBytes(&key.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		c, err := core.NewChain([][]byte{pub})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Restore(c); err != nil {
			t.Fatal(err)
		}
		c.Save = s.SaveBlock
		return s, c
	}

	s, c := open()
	key, _ := s.Key()
	tx := core.Transaction{Type: core.TxIssue, CertHash: cert, Timestamp: 1}
	if err := tx.Sign(key); err != nil {
		t.Fatal(err)
	}
	b, err := core.NewBlock(1, c.Last().Hash, []core.Transaction{tx})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AddBlock(b); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, c = open()
	defer s.Close()
	if got := c.Status(cert); got != "valid" {
		t.Fatalf("setelah restart: %s", got)
	}
}
