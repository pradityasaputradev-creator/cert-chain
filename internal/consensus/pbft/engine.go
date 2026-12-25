// Package pbft: PBFT tiga fase dengan view change, satu block per ronde.
package pbft

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

const (
	baseTimeout = 8 * time.Second
	maxTimeout  = 30 * time.Second
	maxPending  = 100
	maxView     = 10000
)

type Engine struct {
	mu         sync.Mutex
	id         int
	key        *ecdsa.PrivateKey
	validators [][]byte
	quorum     int // 3 dari 4
	chain      *core.Chain
	send       func(Message)
	now        func() time.Time

	pending []core.Transaction // permintaan yang belum masuk block

	// Data untuk block berikutnya (height).
	height    uint64
	view      uint64
	since     time.Time // awal hitungan timeout
	proposal  *core.Block
	committed bool
	votes     map[string]map[int][]byte
	changes   map[int]Message // VIEWCHANGE terbaru dari tiap kampus
	prepared  *Message        // block terakhir yang lolos prepare, beserta buktinya
	mine      []Message       // pesan sendiri di view ini, untuk dikirim ulang
}

func New(id int, key *ecdsa.PrivateKey, validators [][]byte, chain *core.Chain) *Engine {
	e := &Engine{
		id: id, key: key, validators: validators, chain: chain,
		quorum: len(validators)*2/3 + 1,
		send:   func(Message) {},
		now:    time.Now,
	}
	chain.Verify = e.verifyCommits
	e.sync()
	return e
}

func (e *Engine) SetSender(send func(Message)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.send = send
}

// leader bergantian: view 0 kampus 1, view 1 kampus 2, dan seterusnya.
func (e *Engine) leader(view uint64) int {
	return int(view%uint64(len(e.validators))) + 1
}

// Submit dipakai API: buat ISSUE/REVOKE lalu tunggu sampai disepakati.
func (e *Engine) Submit(txType core.TxType, certHash string) error {
	if err := e.request(txType, certHash); err != nil {
		return err
	}
	want := "valid"
	if txType == core.TxRevoke {
		want = "dicabut"
	}
	for i := 0; i < 400; i++ {
		if e.chain.Status(certHash) == want {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("belum mencapai 3 suara, usulan masih menunggu")
}

func (e *Engine) request(txType core.TxType, certHash string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sync()

	for _, tx := range e.pending {
		if tx.Type == txType && tx.CertHash == certHash {
			return nil // sudah antre, cukup ditunggu
		}
	}
	tx := core.Transaction{Type: txType, CertHash: certHash, Timestamp: e.now().Unix()}
	if err := tx.Sign(e.key); err != nil {
		return err
	}
	if _, err := e.buildBlock(tx); err != nil {
		return err
	}
	if !e.addPending(tx) {
		return errors.New("antrean penuh")
	}
	e.send(Message{Type: Request, Tx: &tx, Sender: e.id})
	e.propose(nil)
	return nil
}

// Handle memproses pesan dari kampus lain.
func (e *Engine) Handle(m Message) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sync()

	if m.Type == Request {
		if m.Tx != nil {
			if _, err := e.buildBlock(*m.Tx); err == nil {
				e.addPending(*m.Tx)
				e.propose(nil)
				e.advance()
			}
		}
		return
	}
	if m.Height != e.height || m.View > maxView || !e.authentic(m) {
		return
	}
	switch m.Type {
	case PrePrepare:
		e.onPrePrepare(m)
	case Prepare, Commit:
		e.record(m.Type, m.View, m.Digest, m.Sender, m.Signature)
	case ViewChange:
		e.onViewChange(m)
	}
	e.advance()
}

// Tick dipanggil berkala: kirim ulang pesan dan cek apakah ketua macet.
func (e *Engine) Tick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sync()

	for i := range e.pending {
		e.send(Message{Type: Request, Tx: &e.pending[i], Sender: e.id})
	}
	for _, m := range e.mine {
		e.send(m)
	}
	if len(e.pending) == 0 {
		e.since = e.now()
		return
	}
	// Timeout ganti view baru dihitung setelah 3 kampus ada di view yang sama.
	if e.view > 0 && len(e.changesFor(e.view)) < e.quorum {
		e.since = e.now()
		e.propose(nil)
		return
	}
	timeout := baseTimeout * time.Duration(e.view+1)
	if timeout > maxTimeout {
		timeout = maxTimeout
	}
	if e.now().Sub(e.since) >= timeout {
		e.changeView(e.view + 1)
	} else {
		e.propose(nil)
	}
	e.advance()
}

// sync menyesuaikan antrean dan data ronde dengan isi chain.
func (e *Engine) sync() {
	next := e.chain.Last().Index + 1
	if next == e.height {
		return
	}
	e.height, e.view, e.since = next, 0, e.now()
	e.proposal, e.committed, e.prepared, e.mine = nil, false, nil, nil
	e.votes = map[string]map[int][]byte{}
	e.changes = map[int]Message{}

	var rest []core.Transaction
	for _, tx := range e.pending {
		if _, err := e.buildBlock(tx); err == nil {
			rest = append(rest, tx)
		}
	}
	e.pending = rest
}

func (e *Engine) buildBlock(tx core.Transaction) (core.Block, error) {
	last := e.chain.Last()
	b, err := core.NewBlock(last.Index+1, last.Hash, []core.Transaction{tx})
	if err != nil {
		return b, err
	}
	return b, e.chain.Check(b)
}

func (e *Engine) addPending(tx core.Transaction) bool {
	for _, p := range e.pending {
		if p.Type == tx.Type && p.CertHash == tx.CertHash {
			return true
		}
	}
	if len(e.pending) >= maxPending {
		return false
	}
	if len(e.pending) == 0 {
		e.since = e.now()
	}
	e.pending = append(e.pending, tx)
	return true
}

// propose dijalankan kalau kita ketua view ini dan belum mengusulkan apa pun.
func (e *Engine) propose(justify []Message) {
	if e.leader(e.view) != e.id || e.proposal != nil {
		return
	}
	var block *core.Block
	if e.view > 0 {
		justify = e.changesFor(e.view)
		if len(justify) < e.quorum {
			return
		}
		// Block yang sudah lolos prepare di view lama wajib dipakai lagi.
		if best := highestPrepared(justify); best != nil {
			block = best.Block
		}
	}
	if block == nil {
		if len(e.pending) == 0 {
			return
		}
		b, err := e.buildBlock(e.pending[0])
		if err != nil {
			e.pending = e.pending[1:]
			return
		}
		block = &b
	}
	e.proposal = block
	e.emit(Message{Type: PrePrepare, Digest: block.Hash, Block: block, Justify: justify})
	e.emit(Message{Type: Prepare, Digest: block.Hash})
}

func (e *Engine) onPrePrepare(m Message) {
	if m.View < e.view || m.Sender != e.leader(m.View) || m.Block == nil || m.Block.Hash != m.Digest {
		return
	}
	if m.View == e.view && e.proposal != nil {
		return // hanya satu usulan per view
	}
	if m.View > 0 && !e.justified(m) {
		return
	}
	if err := e.chain.Check(*m.Block); err != nil {
		log.Printf("usulan block %d ditolak: %v", m.Height, err)
		return
	}
	if m.View > e.view {
		e.enterView(m.View)
	}
	for _, vc := range m.Justify {
		e.changes[vc.Sender] = vc
	}
	e.proposal = m.Block
	e.emit(Message{Type: Prepare, Digest: m.Digest})
}

// justified memastikan ketua baru didukung 3 kampus dan memilih block yang benar.
func (e *Engine) justified(m Message) bool {
	seen := map[int]bool{}
	for _, vc := range m.Justify {
		if vc.Type != ViewChange || vc.Height != m.Height || vc.View != m.View || !e.authentic(vc) {
			return false
		}
		seen[vc.Sender] = true
	}
	if len(seen) < e.quorum {
		return false
	}
	best := highestPrepared(m.Justify)
	return best == nil || best.Digest == m.Digest
}

func highestPrepared(changes []Message) *Message {
	var best *Message
	for i := range changes {
		c := &changes[i]
		if c.Block != nil && (best == nil || c.PreparedView > best.PreparedView) {
			best = c
		}
	}
	return best
}

func (e *Engine) enterView(view uint64) {
	e.view, e.since = view, e.now()
	e.proposal, e.committed, e.mine = nil, false, nil
}

func (e *Engine) changeView(view uint64) {
	e.enterView(view)
	m := Message{Type: ViewChange}
	if p := e.prepared; p != nil {
		m.PreparedView, m.Digest, m.Block, m.Cert = p.PreparedView, p.Digest, p.Block, p.Cert
	}
	log.Printf("ketua tidak merespons, pindah ke view %d (ketua: kampus %d)", view, e.leader(view))
	e.emit(m)
	e.propose(nil)
}

func (e *Engine) onViewChange(m Message) {
	if old, ok := e.changes[m.Sender]; ok && old.View > m.View {
		return
	}
	e.changes[m.Sender] = m

	// Ikut pindah kalau 2 kampus lain sudah di view lebih tinggi.
	higher, target := 0, uint64(0)
	for sender, vc := range e.changes {
		if sender != e.id && vc.View > e.view {
			higher++
			if target == 0 || vc.View < target {
				target = vc.View
			}
		}
	}
	if higher > len(e.validators)-e.quorum {
		e.changeView(target)
		return
	}
	e.propose(nil)
}

func (e *Engine) changesFor(view uint64) []Message {
	var out []Message
	for _, vc := range e.changes {
		if vc.View == view {
			out = append(out, vc)
		}
	}
	return out
}

func (e *Engine) authentic(m Message) bool {
	if m.Sender < 1 || m.Sender > len(e.validators) ||
		!crypto.Verify(e.validators[m.Sender-1], m.signingBytes(), m.Signature) {
		return false
	}
	if m.Type != ViewChange || m.Block == nil {
		return true
	}
	// Klaim "sudah prepare" harus disertai block utuh dan 3 tanda tangan.
	return m.PreparedView < m.View && m.Block.Hash == m.Digest && m.Block.Validate() == nil &&
		e.countValid(Prepare, m.Height, m.PreparedView, m.Digest, m.Cert) >= e.quorum
}

func (e *Engine) countValid(typ string, height, view uint64, digest string, votes []core.Vote) int {
	seen := map[int]bool{}
	for _, v := range votes {
		if v.View == view && v.Sender >= 1 && v.Sender <= len(e.validators) &&
			crypto.Verify(e.validators[v.Sender-1], signed(typ, height, view, digest), v.Signature) {
			seen[v.Sender] = true
		}
	}
	return len(seen)
}

func (e *Engine) emit(m Message) {
	m.Height, m.View, m.Sender = e.height, e.view, e.id
	sig, err := crypto.Sign(e.key, m.signingBytes())
	if err != nil {
		log.Println(err)
		return
	}
	m.Signature = sig
	e.mine = append(e.mine, m)
	switch m.Type {
	case Prepare, Commit:
		e.record(m.Type, m.View, m.Digest, e.id, sig)
	case ViewChange:
		e.changes[e.id] = m
	}
	e.send(m)
}

func voteKey(typ string, view uint64, digest string) string {
	return fmt.Sprintf("%s|%d|%s", typ, view, digest)
}

func (e *Engine) record(typ string, view uint64, digest string, sender int, sig []byte) {
	k := voteKey(typ, view, digest)
	if e.votes[k] == nil {
		e.votes[k] = map[int][]byte{}
	}
	e.votes[k][sender] = sig
}

func (e *Engine) collect(typ string, digest string) []core.Vote {
	var out []core.Vote
	for sender, sig := range e.votes[voteKey(typ, e.view, digest)] {
		out = append(out, core.Vote{Sender: sender, View: e.view, Signature: sig})
	}
	return out
}

// advance pindah fase kalau suara sudah cukup.
func (e *Engine) advance() {
	if e.proposal == nil || e.proposal.Index != e.height {
		return
	}
	digest := e.proposal.Hash

	if !e.committed {
		cert := e.collect(Prepare, digest)
		if len(cert) < e.quorum {
			return
		}
		e.committed = true
		e.prepared = &Message{PreparedView: e.view, Digest: digest, Block: e.proposal, Cert: cert}
		e.emit(Message{Type: Commit, Digest: digest})
	}
	commits := e.collect(Commit, digest)
	if len(commits) < e.quorum {
		return
	}
	block := *e.proposal
	block.Commits = commits
	if err := e.chain.AddBlock(block); err != nil {
		log.Println(err)
		return
	}
	log.Printf("block %d disepakati (%d suara, view %d)", block.Index, len(commits), e.view)
	e.sync()
}

// verifyCommits memastikan block membawa tanda tangan dari minimal 3 kampus.
func (e *Engine) verifyCommits(b core.Block) error {
	if len(b.Commits) == 0 || e.countValid(Commit, b.Index, b.Commits[0].View, b.Hash, b.Commits) < e.quorum {
		return errors.New("bukti persetujuan kurang")
	}
	return nil
}
