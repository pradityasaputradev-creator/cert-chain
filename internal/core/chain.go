package core

import (
	"errors"
	"maps"
	"sync"
)

type certState struct {
	issuer  string
	revoked bool
}

type Chain struct {
	mu         sync.RWMutex
	Blocks     []Block
	validators map[string]bool
	certs      map[string]certState

	// Save (opsional) menyimpan block. Kalau gagal, block tidak diterima.
	Save func(Block) error
	// Verify (opsional) mengecek bukti persetujuan sebelum block diterima.
	Verify func(Block) error
}

// NewChain membuat chain dengan daftar public key kampus terdaftar.
func NewChain(validators [][]byte) (*Chain, error) {
	genesis := Block{}
	hash, err := genesis.computeHash()
	if err != nil {
		return nil, err
	}
	genesis.Hash = hash

	c := &Chain{
		Blocks:     []Block{genesis},
		validators: map[string]bool{},
		certs:      map[string]certState{},
	}
	for _, v := range validators {
		c.validators[string(v)] = true
	}
	return c, nil
}

func (c *Chain) Last() Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Blocks[len(c.Blocks)-1]
}

// Check menguji usulan block tanpa menyimpannya.
func (c *Chain) Check(b Block) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, err := c.apply(b)
	return err
}

// apply memvalidasi block dan menghitung status ijazah yang baru.
func (c *Chain) apply(b Block) (map[string]certState, error) {
	last := c.Blocks[len(c.Blocks)-1]
	if b.Index != last.Index+1 || b.PrevHash != last.Hash {
		return nil, errors.New("block tidak nyambung")
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	next := maps.Clone(c.certs)
	for _, tx := range b.Transactions {
		issuer := string(tx.Issuer)
		if !c.validators[issuer] {
			return nil, errors.New("penerbit tidak terdaftar")
		}
		state, exists := next[tx.CertHash]
		switch tx.Type {
		case TxIssue:
			if exists {
				return nil, errors.New("ijazah sudah pernah diterbitkan")
			}
			next[tx.CertHash] = certState{issuer: issuer}
		case TxRevoke:
			if !exists || state.issuer != issuer || state.revoked {
				return nil, errors.New("pencabutan tidak sah")
			}
			state.revoked = true
			next[tx.CertHash] = state
		}
	}

	return next, nil
}

// AddBlock menerima block hanya kalau semua isinya sah.
func (c *Chain) AddBlock(b Block) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	next, err := c.apply(b)
	if err != nil {
		return err
	}
	if c.Verify != nil {
		if err := c.Verify(b); err != nil {
			return err
		}
	}
	if c.Save != nil {
		if err := c.Save(b); err != nil {
			return err
		}
	}
	c.certs = next
	c.Blocks = append(c.Blocks, b)
	return nil
}

// Status dipakai untuk verifikasi ijazah.
func (c *Chain) Status(certHash string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	state, ok := c.certs[certHash]
	switch {
	case !ok:
		return "tidak ditemukan"
	case state.revoked:
		return "dicabut"
	default:
		return "valid"
	}
}
