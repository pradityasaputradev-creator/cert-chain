package network

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/libp2p/go-libp2p"
	p2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
	"github.com/multiformats/go-multiaddr"

	"cert-chain/internal/consensus/pbft"
	"cert-chain/internal/core"
)

const (
	syncProtocol = "/certchain/sync/1.0"
	pbftProtocol = "/certchain/pbft/1.0"
)

// Start menyalakan node P2P di port 9000+id, lalu rutin menarik
// block baru dari kampus lain.
func Start(id int, key *ecdsa.PrivateKey, validators [][]byte, chain *core.Chain, engine *pbft.Engine) (host.Host, error) {
	priv, _, err := p2pcrypto.ECDSAKeyPairFromKey(key)
	if err != nil {
		return nil, err
	}
	// Di Docker tiap kampus punya alamat sendiri (node1, node2, ...).
	docker := os.Getenv("CERTCHAIN_DOCKER") == "1"
	listen := "127.0.0.1"
	if docker {
		listen = "0.0.0.0"
	}
	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/%s/tcp/%d", listen, 9000+id)),
	)
	if err != nil {
		return nil, err
	}

	// Kirim block yang belum dimiliki peminta.
	h.SetStreamHandler(syncProtocol, func(s network.Stream) {
		defer s.Close()
		s.SetDeadline(time.Now().Add(5 * time.Second))
		var height uint64
		if err := json.NewDecoder(io.LimitReader(s, 64)).Decode(&height); err != nil {
			return
		}
		json.NewEncoder(s).Encode(chain.After(height))
	})

	// ID peer diturunkan dari public key di genesis.json.
	var peers []peer.ID
	for i, der := range validators {
		if i+1 == id {
			continue
		}
		pid, err := peerID(der)
		if err != nil {
			h.Close()
			return nil, err
		}
		target := fmt.Sprintf("/ip4/127.0.0.1/tcp/%d", 9001+i)
		if docker {
			target = fmt.Sprintf("/dns4/node%d/tcp/%d", i+1, 9001+i)
		}
		addr, err := multiaddr.NewMultiaddr(target)
		if err != nil {
			h.Close()
			return nil, err
		}
		h.Peerstore().AddAddr(pid, addr, peerstore.PermanentAddrTTL)
		peers = append(peers, pid)
	}

	h.SetStreamHandler(pbftProtocol, func(s network.Stream) {
		defer s.Close()
		s.SetDeadline(time.Now().Add(5 * time.Second))
		var m pbft.Message
		if err := json.NewDecoder(io.LimitReader(s, 1<<20)).Decode(&m); err == nil {
			engine.Handle(m)
		}
	})
	engine.SetSender(func(m pbft.Message) {
		for _, pid := range peers {
			go send(h, pid, m)
		}
	})

	go func() {
		for range time.Tick(2 * time.Second) {
			engine.Retransmit()
			for _, pid := range peers {
				pull(h, pid, chain)
			}
		}
	}()
	return h, nil
}

func peerID(der []byte) (peer.ID, error) {
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return "", err
	}
	pub, ok := parsed.(*ecdsa.PublicKey)
	if !ok {
		return "", errors.New("bukan kunci ECDSA")
	}
	p2pPub, err := p2pcrypto.ECDSAPublicKeyFromPubKey(*pub)
	if err != nil {
		return "", err
	}
	return peer.IDFromPublicKey(p2pPub)
}

func pull(h host.Host, pid peer.ID, chain *core.Chain) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := h.NewStream(ctx, pid, syncProtocol)
	if err != nil {
		return // kampus itu sedang mati
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(5 * time.Second))

	if err := json.NewEncoder(s).Encode(chain.Last().Index); err != nil {
		return
	}
	var blocks []core.Block
	if err := json.NewDecoder(io.LimitReader(s, 10<<20)).Decode(&blocks); err != nil {
		return
	}
	for _, b := range blocks {
		if b.Index <= chain.Last().Index {
			continue
		}
		if err := chain.AddBlock(b); err != nil {
			log.Printf("block %d ditolak: %v", b.Index, err)
			return
		}
		log.Printf("block %d diterima dari kampus lain", b.Index)
	}
}

func send(h host.Host, pid peer.ID, m pbft.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, err := h.NewStream(ctx, pid, pbftProtocol)
	if err != nil {
		return // kampus itu sedang mati
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(5 * time.Second))
	json.NewEncoder(s).Encode(m)
}
