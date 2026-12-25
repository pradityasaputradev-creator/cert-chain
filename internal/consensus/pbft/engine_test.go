package pbft

import (
	"testing"
	"time"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

type cluster struct {
	engines []*Engine
	chains  []*core.Chain
	queue   []Message
	dead    map[int]bool
	drop    func(Message) bool
	clock   time.Time
}

func newCluster(t *testing.T) *cluster {
	c := &cluster{dead: map[int]bool{}, clock: time.Unix(1000, 0)}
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
		pubs = append(pubs, p)
		e := &Engine{key: k}
		c.engines = append(c.engines, e)
	}
	for i := range c.engines {
		chain, err := core.NewChain(pubs)
		if err != nil {
			t.Fatal(err)
		}
		e := New(i+1, c.engines[i].key, pubs, chain)
		e.now = func() time.Time { return c.clock }
		e.SetSender(func(m Message) { c.queue = append(c.queue, m) })
		c.engines[i] = e
		c.chains = append(c.chains, chain)
	}
	return c
}

func (c *cluster) flush() {
	for len(c.queue) > 0 {
		m := c.queue[0]
		c.queue = c.queue[1:]
		if c.dead[m.Sender] || (c.drop != nil && c.drop(m)) {
			continue
		}
		for i, e := range c.engines {
			if i+1 != m.Sender && !c.dead[i+1] {
				e.Handle(m)
			}
		}
	}
}

// wait mensimulasikan waktu berjalan.
func (c *cluster) wait(seconds int) {
	for s := 0; s < seconds; s += 2 {
		c.clock = c.clock.Add(2 * time.Second)
		for i, e := range c.engines {
			if !c.dead[i+1] {
				e.Tick()
			}
		}
		c.flush()
	}
}

func (c *cluster) submit(t *testing.T, node int, typ core.TxType, cert string) {
	if err := c.engines[node-1].request(typ, cert); err != nil {
		t.Fatal(err)
	}
	c.flush()
}

func (c *cluster) expect(t *testing.T, cert, want string, nodes ...int) {
	t.Helper()
	for _, n := range nodes {
		if got := c.chains[n-1].Status(cert); got != want {
			t.Fatalf("kampus %d: %q, seharusnya %q", n, got, want)
		}
	}
}

var cert = crypto.Hash([]byte("ijazah"))

func TestNormal(t *testing.T) {
	c := newCluster(t)
	c.submit(t, 1, core.TxIssue, cert)
	c.expect(t, cert, "valid", 1, 2, 3, 4)
	c.submit(t, 1, core.TxRevoke, cert)
	c.expect(t, cert, "dicabut", 1, 2, 3, 4)
}

func TestLeaderDead(t *testing.T) {
	c := newCluster(t)
	c.dead[1] = true
	c.submit(t, 3, core.TxIssue, cert)
	c.expect(t, cert, "tidak ditemukan", 2, 3, 4)
	c.wait(20)
	c.expect(t, cert, "valid", 2, 3, 4)
}

func TestTwoDeadThenRecover(t *testing.T) {
	c := newCluster(t)
	c.dead[1], c.dead[4] = true, true
	c.submit(t, 2, core.TxIssue, cert)
	c.wait(120)
	c.expect(t, cert, "tidak ditemukan", 2, 3)
	c.dead[4] = false
	c.wait(120)
	c.expect(t, cert, "valid", 2, 3, 4)
}

// Ketua mati setelah block lolos prepare: ketua baru wajib memakai block yang sama.
func TestPreparedBlockSurvivesViewChange(t *testing.T) {
	c := newCluster(t)
	var first string
	c.drop = func(m Message) bool {
		if m.Type == PrePrepare {
			first = m.Digest
		}
		return m.Type == Commit
	}
	c.submit(t, 1, core.TxIssue, cert)
	c.drop, c.dead[1] = nil, true
	c.wait(20)
	c.expect(t, cert, "valid", 2, 3, 4)
	for _, chain := range c.chains[1:] {
		if chain.Last().Hash != first {
			t.Fatal("block berganti setelah view change")
		}
	}
}
