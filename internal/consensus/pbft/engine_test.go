package pbft

import (
	"crypto/ecdsa"
	"testing"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

// run mensimulasikan 4 kampus; yang ada di dead tidak menerima pesan.
func run(t *testing.T, dead map[int]bool) []string {
	var keys []*ecdsa.PrivateKey
	var pubs [][]byte
	for i := 0; i < 4; i++ {
		k, err := crypto.GenerateKey()
		if err != nil {
			t.Fatal(err)
		}
		p, err := crypto.PublicKeyBytes(&k.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		keys, pubs = append(keys, k), append(pubs, p)
	}
	var chains []*core.Chain
	var engines []*Engine
	var queue []Message
	for i := 0; i < 4; i++ {
		c, err := core.NewChain(pubs)
		if err != nil {
			t.Fatal(err)
		}
		e := New(i+1, keys[i], pubs, c)
		e.SetSender(func(m Message) { queue = append(queue, m) })
		chains, engines = append(chains, c), append(engines, e)
	}
	cert := crypto.Hash([]byte("ijazah"))
	if err := engines[0].propose(core.TxIssue, cert); err != nil {
		t.Fatal(err)
	}
	for len(queue) > 0 {
		m := queue[0]
		queue = queue[1:]
		for i, e := range engines {
			if i+1 != m.Sender && !dead[i+1] {
				e.Handle(m)
			}
		}
	}
	var status []string
	for _, c := range chains {
		status = append(status, c.Status(cert))
	}
	return status
}

func TestQuorum(t *testing.T) {
	for i, s := range run(t, nil) {
		if s != "valid" {
			t.Fatalf("semua hidup, kampus %d: %s", i+1, s)
		}
	}
	got := run(t, map[int]bool{4: true})
	if got[0] != "valid" || got[1] != "valid" || got[2] != "valid" {
		t.Fatalf("1 mati harus tetap sepakat: %v", got)
	}
	if got := run(t, map[int]bool{3: true, 4: true}); got[0] == "valid" {
		t.Fatal("2 mati tidak boleh sepakat")
	}
}
