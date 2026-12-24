package storage

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"

	badger "github.com/dgraph-io/badger/v4"

	"cert-chain/internal/core"
	"cert-chain/internal/crypto"
)

type Store struct{ db *badger.DB }

func Open(dir string) (*Store, error) {
	db, err := badger.Open(badger.DefaultOptions(dir).WithLogger(nil).WithSyncWrites(true))
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Key memuat kunci node, atau membuatnya saat pertama kali jalan.
func (s *Store) Key() (*ecdsa.PrivateKey, error) {
	var key *ecdsa.PrivateKey
	err := s.db.Update(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("key"))
		if errors.Is(err, badger.ErrKeyNotFound) {
			if key, err = crypto.GenerateKey(); err != nil {
				return err
			}
			der, err := x509.MarshalECPrivateKey(key)
			if err != nil {
				return err
			}
			return txn.Set([]byte("key"), der)
		}
		if err != nil {
			return err
		}
		return item.Value(func(der []byte) error {
			key, err = x509.ParseECPrivateKey(der)
			return err
		})
	})
	return key, err
}

func (s *Store) SaveBlock(b core.Block) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	// Nomor diberi nol di depan supaya urutannya benar.
	id := []byte(fmt.Sprintf("block:%020d", b.Index))
	return s.db.Update(func(txn *badger.Txn) error { return txn.Set(id, data) })
}

// Restore memuat semua block dan memvalidasi ulang satu per satu.
func (s *Store) Restore(chain *core.Chain) error {
	return s.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		prefix := []byte("block:")
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			var b core.Block
			err := it.Item().Value(func(data []byte) error { return json.Unmarshal(data, &b) })
			if err != nil {
				return err
			}
			if err := chain.AddBlock(b); err != nil {
				return fmt.Errorf("block %d rusak: %w", b.Index, err)
			}
		}
		return nil
	})
}
