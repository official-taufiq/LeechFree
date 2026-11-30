package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"

	"github.com/official-taufiq/LeechFree/bencode"
	"github.com/official-taufiq/LeechFree/httpconn"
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

	u, err := url.Parse(metaInfo.Announce)
	if err != nil {
		log.Fatal(err)
	}

	peerID := make([]byte, 20)
	rand.Read(peerID)

	switch u.Scheme {
	case "http":
		announceRes, err := httpconn.Connect(u, metaInfo, peerID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(announceRes)
	case "https":
		announceRes, err := httpconn.Connect(u, metaInfo, peerID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(announceRes)
	case "udp":
		announceRes, err := udpconn.Connect(u, metaInfo, peerID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(announceRes.Leechers)
		fmt.Println(announceRes.Seeders)

	default:
		log.Fatalf("invalid Scheme:%s, only supports http & udp", u.Scheme)
	}
}
