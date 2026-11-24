// Package udpconn implements the udp connection for announce with a udp scheme.
package udpconn

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/url"
	"time"

	"github.com/official-taufiq/LeechFree/torrent"
)

func Connect(u *url.URL, t *torrent.MetaInfo, peerID []byte) error {
	const protocolID uint64 = 0x41727101980

	udpAddr, err := net.ResolveUDPAddr("udp", u.String())
	if err != nil {
		return err
	}
	UDPconn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return err
	}
	defer UDPconn.Close()

	if err := UDPconn.SetReadDeadline(time.Now().Add(time.Second * 10)); err != nil {
		return err
	}

	var txID uint32
	if err = binary.Read(rand.Reader, binary.BigEndian, &txID); err != nil {
		return err
	}

	req := new(bytes.Buffer)
	_ = binary.Write(req, binary.BigEndian, protocolID)
	_ = binary.Write(req, binary.BigEndian, uint32(0))
	_ = binary.Write(req, binary.BigEndian, txID)

	if _, err = UDPconn.Write(req.Bytes()); err != nil {
		return err
	}

	resp := make([]byte, 16)

	n, err := UDPconn.Read(resp)
	if err != nil {
		return err
	}

	if n < 16 {
		return errors.New("invalid response from announce")
	}
	resAction := binary.BigEndian.Uint32(resp[0:4])
	resTxID := binary.BigEndian.Uint32(resp[4:8])
	connID := binary.BigEndian.Uint64(resp[8:16])

	if resTxID != txID || resAction != 0 {
		return errors.New("invalid connect response from header")
	}
	addr, err := updAnnounce(UDPconn, connID, t, peerID, 6887)
	return nil
}

func updAnnounce(UDPconn *net.UDPConn, connID uint64, t *torrent.MetaInfo, peerID []byte, port uint16) ([]net.TCPAddr, error) {
	var txID uint32
	if err := binary.Read(rand.Reader, binary.BigEndian, &txID); err != nil {
		return nil, err
	}

	req := new(bytes.Buffer)
	_ = binary.Write(req, binary.BigEndian, connID)
	_ = binary.Write(req, binary.BigEndian, uint32(1))
	_ = binary.Write(req, binary.BigEndian, txID)
	req.Write(t.InfoHash[:])
	req.Write(peerID[:])
	_ = binary.Write(req, binary.BigEndian, uint64(0))
	_ = binary.Write(req, binary.BigEndian, uint64(t.Info.Length))
	_ = binary.Write(req, binary.BigEndian, uint64(0))
	_ = binary.Write(req, binary.BigEndian, uint32(2))
	_ = binary.Write(req, binary.BigEndian, uint32(0))
	_ = binary.Write(req, binary.BigEndian, 1234)
	_ = binary.Write(req, binary.BigEndian, int32(-1))
	_ = binary.Write(req, binary.BigEndian, port)

	return nil, nil
}
