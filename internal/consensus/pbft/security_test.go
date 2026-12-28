package pbft

import (
	"testing"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

// Ketua curang: kampus 2 diberi block A, kampus 3 dan 4 diberi block B.
func TestEquivocatingLeader(t *testing.T) {
	c := newCluster(t)
	bad := c.engines[0]
	c.dead[1] = true // pesan kampus 1 dibuat manual di bawah

	send := func(name string, targets ...int) string {
		tx := core.Transaction{Type: core.TxIssue, CertHash: crypto.Hash([]byte(name)), Timestamp: 1}
		if err := tx.Sign(bad.key); err != nil {
			t.Fatal(err)
		}
		block, err := bad.buildBlock(tx)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []Message{
			{Type: PrePrepare, Digest: block.Hash, Block: &block},
			{Type: Prepare, Digest: block.Hash},
		} {
			m.Height, m.Sender = 1, 1
			if m.Signature, err = crypto.Sign(bad.key, m.signingBytes()); err != nil {
				t.Fatal(err)
			}
			for _, n := range targets {
				c.engines[n-1].Handle(m)
				// Semua kampus jujur tetap menerima transaksinya.
				for i := 1; i < 4; i++ {
					c.engines[i].Handle(Message{Type: Request, Tx: &tx, Sender: 1})
				}
			}
		}
		return block.Hash
	}
	send("A", 2)
	hashB := send("B", 3, 4)
	c.flush()
	c.wait(60)

	for n := 2; n <= 4; n++ {
		chain := c.chains[n-1]
		if len(chain.Blocks) < 2 || chain.Blocks[1].Hash != hashB {
			t.Fatalf("kampus %d tidak sepakat pada block yang sama", n)
		}
	}
}

// Aturan cabut dan replay dicek oleh chain di setiap node, bukan oleh API.
func TestRevokeAndReplayRules(t *testing.T) {
	c := newCluster(t)
	sign := func(node int, typ core.TxType) core.Transaction {
		tx := core.Transaction{Type: typ, CertHash: cert, Timestamp: 1}
		if err := tx.Sign(c.engines[node-1].key); err != nil {
			t.Fatal(err)
		}
		return tx
	}
	rejected := func(label string, tx core.Transaction) {
		t.Helper()
		for i, e := range c.engines {
			if _, err := e.buildBlock(tx); err == nil {
				t.Fatalf("%s diterima kampus %d", label, i+1)
			}
		}
	}

	c.submit(t, 1, core.TxIssue, cert)
	issued := c.chains[0].Last().Transactions[0]
	rejected("cabut oleh kampus lain", sign(2, core.TxRevoke))
	rejected("replay terbit", issued)

	c.submit(t, 1, core.TxRevoke, cert)
	revoked := c.chains[0].Last().Transactions[0]
	rejected("replay cabut", revoked)
	rejected("replay terbit setelah dicabut", issued)
}
