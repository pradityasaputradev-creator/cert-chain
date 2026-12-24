package core

import (
	"crypto/ecdsa"
	"encoding/json"
	"errors"

	"cert-chain/internal/crypto"
)

type TxType string

const (
	TxIssue  TxType = "ISSUE"
	TxRevoke TxType = "REVOKE"
)

type Transaction struct {
	Type      TxType `json:"type"`
	CertHash  string `json:"cert_hash"`
	Issuer    []byte `json:"issuer"`
	Timestamp int64  `json:"timestamp"`
	Signature []byte `json:"signature,omitempty"`
}

// signingBytes: isi transaksi tanpa tanda tangan.
func (t Transaction) signingBytes() ([]byte, error) {
	t.Signature = nil
	return json.Marshal(t)
}

// Sign mengisi Issuer dan Signature.
func (t *Transaction) Sign(key *ecdsa.PrivateKey) error {
	pub, err := crypto.PublicKeyBytes(&key.PublicKey)
	if err != nil {
		return err
	}
	t.Issuer = pub
	data, err := t.signingBytes()
	if err != nil {
		return err
	}
	t.Signature, err = crypto.Sign(key, data)
	return err
}

// Validate cek format dan tanda tangan. Cek apakah Issuer adalah
// kampus terdaftar dilakukan nanti di level chain.
func (t Transaction) Validate() error {
	if t.Type != TxIssue && t.Type != TxRevoke {
		return errors.New("tipe transaksi tidak dikenal")
	}
	if len(t.CertHash) != 64 {
		return errors.New("cert hash harus SHA-256 hex")
	}
	data, err := t.signingBytes()
	if err != nil {
		return err
	}
	if !crypto.Verify(t.Issuer, data, t.Signature) {
		return errors.New("tanda tangan tidak valid")
	}
	return nil
}
