package pbft

import (
	"fmt"

	"cert-chain/internal/core"
)

const (
	Request    = "REQUEST"
	PrePrepare = "PREPREPARE"
	Prepare    = "PREPARE"
	Commit     = "COMMIT"
	ViewChange = "VIEWCHANGE"
)

type Message struct {
	Type   string      `json:"type"`
	Height uint64      `json:"height"`
	View   uint64      `json:"view"`
	Digest string      `json:"digest"`
	Block  *core.Block `json:"block,omitempty"`

	Tx           *core.Transaction `json:"tx,omitempty"`            // REQUEST
	PreparedView uint64            `json:"prepared_view,omitempty"` // VIEWCHANGE
	Cert         []core.Vote       `json:"cert,omitempty"`          // VIEWCHANGE: bukti prepare
	Justify      []Message         `json:"justify,omitempty"`       // PREPREPARE pada view > 0

	Sender    int    `json:"sender"`
	Signature []byte `json:"signature"`
}

// signed adalah isi yang ditandatangani. Format view 0 sama dengan versi lama,
// supaya block yang sudah tersimpan tetap bisa diverifikasi.
func signed(typ string, height, view uint64, digest string) []byte {
	if view == 0 {
		return []byte(fmt.Sprintf("certchain|%s|%d|%s", typ, height, digest))
	}
	return []byte(fmt.Sprintf("certchain|%s|%d|v%d|%s", typ, height, view, digest))
}

func (m Message) signingBytes() []byte {
	if m.Type == ViewChange {
		return signed(m.Type, m.Height, m.View, fmt.Sprintf("%d|%s", m.PreparedView, m.Digest))
	}
	return signed(m.Type, m.Height, m.View, m.Digest)
}
