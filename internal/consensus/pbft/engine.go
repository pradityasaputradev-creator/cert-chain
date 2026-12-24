// Package pbft: tiga fase PBFT dengan ketua tetap (belum ada view change).
package pbft

import (
	"crypto/ecdsa"
	"errors"
	"log"
	"sync"
	"time"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

const leader = 1

type Engine struct {
	mu         sync.Mutex
	id         int
	key        *ecdsa.PrivateKey
	validators [][]byte
	quorum     int
	chain      *core.Chain
	send       func(Message)

	// Data ronde yang sedang berjalan (block berikutnya).
	proposal *core.Block
	votes    map[string]map[int][]byte // jenis+digest -> pengirim -> tanda tangan
	mine     []Message                 // pesan sendiri, untuk dikirim ulang
}

func New(id int, key *ecdsa.PrivateKey, validators [][]byte, chain *core.Chain) *Engine {
	e := &Engine{
		id: id, key: key, validators: validators, chain: chain,
		quorum: len(validators)*2/3 + 1, // 3 dari 4
		send:   func(Message) {},
		votes:  map[string]map[int][]byte{},
	}
	chain.Verify = e.verifyCommits
	return e
}

func (e *Engine) SetSender(send func(Message)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.send = send
}

// Submit dipakai API: usulkan ISSUE/REVOKE lalu tunggu sampai disepakati.
func (e *Engine) Submit(txType core.TxType, certHash string) error {
	if err := e.propose(txType, certHash); err != nil {
		return err
	}
	want := "valid"
	if txType == core.TxRevoke {
		want = "dicabut"
	}
	for i := 0; i < 100; i++ {
		if e.chain.Status(certHash) == want {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("belum mencapai 3 suara, usulan masih menunggu")
}

func (e *Engine) propose(txType core.TxType, certHash string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reset()

	if e.id != leader {
		return errors.New("sementara hanya kampus 1 (ketua) yang bisa menerbitkan atau mencabut")
	}
	if e.proposal != nil {
		return errors.New("masih ada usulan yang menunggu suara")
	}
	tx := core.Transaction{Type: txType, CertHash: certHash, Timestamp: time.Now().Unix()}
	if err := tx.Sign(e.key); err != nil {
		return err
	}
	last := e.chain.Last()
	block, err := core.NewBlock(last.Index+1, last.Hash, []core.Transaction{tx})
	if err != nil {
		return err
	}
	if err := e.chain.Check(block); err != nil {
		return err
	}
	e.proposal = &block
	if err := e.emit(PrePrepare, block.Hash, &block); err != nil {
		return err
	}
	// Pre-prepare dari ketua dihitung sebagai suara prepare-nya.
	return e.emit(Prepare, block.Hash, nil)
}

// Handle memproses pesan dari kampus lain.
func (e *Engine) Handle(m Message) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reset()

	if m.Sender < 1 || m.Sender > len(e.validators) || m.Height != e.chain.Last().Index+1 {
		return
	}
	if !crypto.Verify(e.validators[m.Sender-1], signed(m.Type, m.Height, m.Digest), m.Signature) {
		return
	}
	switch m.Type {
	case PrePrepare:
		// Hanya ketua, dan hanya satu usulan per nomor block.
		if m.Sender != leader || e.proposal != nil || m.Block == nil || m.Block.Hash != m.Digest {
			return
		}
		if err := e.chain.Check(*m.Block); err != nil {
			log.Printf("usulan block %d ditolak: %v", m.Height, err)
			return
		}
		e.proposal = m.Block
		if err := e.emit(Prepare, m.Digest, nil); err != nil {
			log.Println(err)
		}
	case Prepare, Commit:
		e.record(m.Type, m.Digest, m.Sender, m.Signature)
	}
	e.advance()
}

// Retransmit mengirim ulang pesan ronde yang belum selesai.
func (e *Engine) Retransmit() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reset()
	for _, m := range e.mine {
		e.send(m)
	}
}

// reset membuang data ronde lama kalau chain sudah maju.
func (e *Engine) reset() {
	next := e.chain.Last().Index + 1
	stale := e.proposal != nil && e.proposal.Index != next
	for _, m := range e.mine {
		stale = stale || m.Height != next
	}
	if stale {
		e.proposal, e.mine = nil, nil
		e.votes = map[string]map[int][]byte{}
	}
}

func (e *Engine) emit(typ, digest string, block *core.Block) error {
	height := e.chain.Last().Index + 1
	sig, err := crypto.Sign(e.key, signed(typ, height, digest))
	if err != nil {
		return err
	}
	m := Message{Type: typ, Height: height, Digest: digest, Block: block, Sender: e.id, Signature: sig}
	e.mine = append(e.mine, m)
	if typ != PrePrepare {
		e.record(typ, digest, e.id, sig)
	}
	e.send(m)
	return nil
}

func (e *Engine) record(typ, digest string, sender int, sig []byte) {
	k := typ + digest
	if e.votes[k] == nil {
		e.votes[k] = map[int][]byte{}
	}
	e.votes[k][sender] = sig
}

// advance pindah fase kalau suara sudah cukup.
func (e *Engine) advance() {
	if e.proposal == nil {
		return
	}
	digest := e.proposal.Hash

	committed := false
	for _, m := range e.mine {
		committed = committed || m.Type == Commit
	}
	if !committed && len(e.votes[Prepare+digest]) >= e.quorum {
		if err := e.emit(Commit, digest, nil); err != nil {
			log.Println(err)
			return
		}
	}
	if len(e.votes[Commit+digest]) >= e.quorum {
		block := *e.proposal
		block.Commits = nil
		for sender, sig := range e.votes[Commit+digest] {
			block.Commits = append(block.Commits, core.Vote{Sender: sender, Signature: sig})
		}
		if err := e.chain.AddBlock(block); err != nil {
			log.Println(err)
			return
		}
		log.Printf("block %d disepakati (%d suara)", block.Index, len(block.Commits))
		// Pesan disimpan sampai ronde berikutnya, agar yang tertinggal tetap menerimanya.
	}
}

// verifyCommits memastikan block membawa tanda tangan dari minimal 3 kampus.
func (e *Engine) verifyCommits(b core.Block) error {
	seen := map[int]bool{}
	for _, v := range b.Commits {
		if v.Sender >= 1 && v.Sender <= len(e.validators) &&
			crypto.Verify(e.validators[v.Sender-1], signed(Commit, b.Index, b.Hash), v.Signature) {
			seen[v.Sender] = true
		}
	}
	if len(seen) < e.quorum {
		return errors.New("bukti persetujuan kurang")
	}
	return nil
}
