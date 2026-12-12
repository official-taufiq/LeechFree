package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"

	"github.com/official-taufiq/LeechFree/announceres"
	"github.com/official-taufiq/LeechFree/bencode"
	"github.com/official-taufiq/LeechFree/httpconn"
	"github.com/official-taufiq/LeechFree/tcphandshake"
	"github.com/official-taufiq/LeechFree/torrent"
	"github.com/official-taufiq/LeechFree/udpconn"
)

func main() {
	fileName := os.Args[1]
	if fileName == "" {
		log.Fatal("enter file path")
	}
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	b, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	bc, infoHash, err := bencode.Unmarshal(b)
	if err != nil {
		log.Fatal(err)
	}

	metaInfo, err := torrent.Parse(bc, infoHash)
	if err != nil {
		log.Fatal(err)
	}

	peerID := make([]byte, 20)
	rand.Read(peerID)

	announceRes, err := Announce(metaInfo, peerID)
	if err != nil {
		log.Fatal(err)
	}

	if err = tcphandshake.Connect(announceRes.Peers[0], peerID, metaInfo); err != nil {
		log.Fatal(err)
	}
}

func Announce(t *torrent.MetaInfo, peerID []byte) (*announceres.AnnounceRes, error) {
	u, err := url.Parse(t.Announce)
	if err != nil {
		return nil, err
	}

	switch u.Scheme {
	case "http", "https":
		return httpconn.Connect(u, t, peerID)
	case "udp":
		return udpconn.Connect(u, t, peerID)
	default:
		return nil, fmt.Errorf("unsupported tracker protocol:%s", u.Scheme)
	}
}
