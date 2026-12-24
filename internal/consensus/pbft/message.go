package pbft

import (
	"fmt"

	"cert-chain/internal/core"
)

const (
	PrePrepare = "PREPREPARE"
	Prepare    = "PREPARE"
	Commit     = "COMMIT"
)

type Message struct {
	Type      string      `json:"type"`
	Height    uint64      `json:"height"`
	Digest    string      `json:"digest"`
	Block     *core.Block `json:"block,omitempty"`
	Sender    int         `json:"sender"`
	Signature []byte      `json:"signature"`
}

// signed adalah isi yang ditandatangani. Isi block sudah diwakili Digest.
func signed(typ string, height uint64, digest string) []byte {
	return []byte(fmt.Sprintf("certchain|%s|%d|%s", typ, height, digest))
}
