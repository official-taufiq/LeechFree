// Package udpconn implements the udp connection for announce with a udp scheme.
package udpconn

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/official-taufiq/LeechFree/announceres"
	"github.com/official-taufiq/LeechFree/torrent"
)

const (
	udpProtocolID  = 0x41727101980
	actionConnect  = 0
	actionAnnounce = 1
	actionError    = 3
)

func Connect(u *url.URL, t *torrent.MetaInfo, peerID []byte) (*announceres.AnnounceRes, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", u.Host)
	if err != nil {
		return nil, err
	}
	UDPconn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, err
	}
	defer UDPconn.Close()

	if err := UDPconn.SetReadDeadline(time.Now().Add(time.Second * 10)); err != nil {
		return nil, err
	}

	var txID uint32
	if err = binary.Read(rand.Reader, binary.BigEndian, &txID); err != nil {
		return nil, err
	}

	req := new(bytes.Buffer)
	_ = binary.Write(req, binary.BigEndian, uint64(udpProtocolID))
	_ = binary.Write(req, binary.BigEndian, uint32(actionConnect))
	_ = binary.Write(req, binary.BigEndian, txID)

	if _, err = UDPconn.Write(req.Bytes()); err != nil {
		return nil, err
	}

	resp := make([]byte, 16)

	n, err := UDPconn.Read(resp)
	if err != nil {
		return nil, err
	}

	if n < 16 {
		return nil, errors.New("invalid response from announce")
	}
	resAction := binary.BigEndian.Uint32(resp[0:4])
	resTxID := binary.BigEndian.Uint32(resp[4:8])
	connID := binary.BigEndian.Uint64(resp[8:16])

	if resTxID != txID || resAction != 0 {
		return nil, errors.New("invalid connect response from header")
	}
	annouceRes, err := updAnnounce(UDPconn, connID, t, peerID, 6887, uint32(2))
	if err != nil {
		return nil, err
	}

	return annouceRes, nil
}

func updAnnounce(UDPconn *net.UDPConn, connID uint64, t *torrent.MetaInfo, peerID []byte, port uint16, event uint32) (*announceres.AnnounceRes, error) {
	var txID uint32
	if err := binary.Read(rand.Reader, binary.BigEndian, &txID); err != nil {
		return nil, err
	}

	req := new(bytes.Buffer)
	_ = binary.Write(req, binary.BigEndian, connID)
	_ = binary.Write(req, binary.BigEndian, uint32(actionAnnounce))
	_ = binary.Write(req, binary.BigEndian, txID)
	req.Write(t.InfoHash[:])
	req.Write(peerID[:])
	_ = binary.Write(req, binary.BigEndian, uint64(0))
	_ = binary.Write(req, binary.BigEndian, uint64(t.Info.Length))
	_ = binary.Write(req, binary.BigEndian, uint64(0))
	_ = binary.Write(req, binary.BigEndian, uint32(event))
	_ = binary.Write(req, binary.BigEndian, uint32(0))
	_ = binary.Write(req, binary.BigEndian, uint32(1234))
	_ = binary.Write(req, binary.BigEndian, int32(-1))
	_ = binary.Write(req, binary.BigEndian, port)

	if _, err := UDPconn.Write(req.Bytes()); err != nil {
		return nil, err
	}

	b := make([]byte, 2048)

	n, err := UDPconn.Read(b)
	if err != nil {
		return nil, err
	}

	if n < 20 {
		return nil, errors.New("short announce response")
	}

	resAction := binary.BigEndian.Uint32(b[0:4])
	resTxID := binary.BigEndian.Uint32(b[4:8])
	if resAction == actionError {
		if resTxID != txID {
			return nil, errors.New("mismatched announce response")
		}
		return nil, fmt.Errorf("tracker returned error: %s", string(b[8:n]))
	}

	if resAction != actionAnnounce || resTxID != txID {
		return nil, errors.New("mismatched annouce response")
	}

	leechers := binary.BigEndian.Uint32(b[12:16])
	seeders := binary.BigEndian.Uint32(b[16:20])
	interval := time.Duration(binary.BigEndian.Uint32(b[8:12])) * time.Second
	peerBytes := b[20:n]
	numPeers := len(peerBytes) / 6
	peers := make([]net.TCPAddr, 0, numPeers)

	for i := range numPeers {
		offset := i * 6
		ip := net.IP(peerBytes[offset : offset+4])
		p := binary.BigEndian.Uint16(peerBytes[offset+4 : offset+6])
		peers = append(peers, net.TCPAddr{IP: ip, Port: int(p)})
	}
	annouceRes := &announceres.AnnounceRes{
		Leechers: leechers,
		Seeders:  seeders,
		Interval: interval,
		Peers:    peers,
	}
	return annouceRes, nil
}
