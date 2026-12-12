// Package tcphandshake makes a tcp connection with a single peer.
package tcphandshake

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/official-taufiq/LeechFree/message"
	"github.com/official-taufiq/LeechFree/torrent"
)

type PeerClient struct {
	Conn     net.Conn
	Choked   bool
	Bitfield message.Bitfield
	PeerID   [20]byte
	InfoHash [20]byte
}

func Connect(addr net.TCPAddr, peerID []byte, t *torrent.MetaInfo) (*PeerClient, error) {
	const pstr = "BitTorrent protocol"
	b := serialize(pstr, peerID, t.InfoHash[:])

	conn, err := net.DialTimeout("tcp", addr.String(), time.Second*3)
	if err != nil {
		return nil, err
	}
	if err = conn.SetDeadline(time.Now().Add(time.Second * 10)); err != nil {
		return nil, err
	}
	if _, err = conn.Write(b); err != nil {
		return nil, err
	}
	clientPeerID, err := readHandshake(conn, t.InfoHash[:])
	if err != nil {
		return nil, err
	}

	bfLen := ((len(t.Info.Pieces) / 20) + 7) / 8
	c := &PeerClient{
		Conn:     conn,
		Choked:   true, // All peers start choked by protocol spec
		Bitfield: make(message.Bitfield, bfLen),
		PeerID:   [20]byte(clientPeerID),
		InfoHash: t.InfoHash,
	}
	if err = c.SendInterested(); err != nil {
		conn.Close()
		return nil, err
	}
	for c.Choked {
		msg, err := message.Read(c.Conn)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("failed during unchoke wait: %w", err)
		}
		if msg == nil {
			continue // Keep-alive
		}

		switch msg.ID {
		case message.MsgBitfield:
			// Copy peer's bitfield into our buffer
			copy(c.Bitfield, msg.Payload)
		case message.MsgHave:
			idx, err := message.ParseHave(msg)
			if err == nil {
				c.Bitfield.SetPiece(idx)
			}
		case message.MsgUnchoke:
			c.Choked = false
		case message.MsgChoke:
			c.Choked = true
		}
	}

	// Clear setup deadline (workers will set per-piece deadlines during downloads)
	_ = conn.SetDeadline(time.Time{})
	return c, nil
}

func serialize(pstr string, peerID, infoHash []byte) []byte {
	buf := make([]byte, 68)
	buf[0] = 19
	ptr := 1
	ptr += copy(buf[ptr:], pstr)
	ptr += 8
	ptr += copy(buf[ptr:], infoHash[:])
	copy(buf[ptr:], peerID[:])

	return buf
}

func readHandshake(conn net.Conn, infoHash []byte) ([]byte, error) {
	handshakeBuf := make([]byte, 68)
	n, err := conn.Read(handshakeBuf)
	if err != nil {
		return nil, err
	}
	if n < 68 {
		return nil, errors.New("handshake return length smaller than 68 bytes")
	}
	if !bytes.Equal(infoHash[:], handshakeBuf[28:48]) {
		return nil, errors.New("info hash doens't match")
	}

	return handshakeBuf[48:], nil
}

func (c *PeerClient) SendInterested() error {
	msg := &message.Message{ID: message.MsgInterested}
	return message.Write(c.Conn, msg)
}
