package main

import (
	"errors"
	"net"
	"time"
)

func Connect(addr net.TCPAddr, peerID, infoHash [20]byte) error {
	const pstr = "BitTorent protocol"
	b := serialize(pstr, peerID, infoHash)

	conn, err := net.DialTimeout("tcp", addr.String(), time.Second*3)
	if err != nil {
		return err
	}
	if err = conn.SetDeadline(time.Now().Add(time.Second * 10)); err != nil {
		return err
	}
	if _, err = conn.Write(b); err != nil {
		return err
	}
	resp := make([]byte, 68)
	n, err := conn.Read(resp)
	if err != nil {
		return err
	}
	if n < 68 {
		return errors.New("invalid response length")
	}

	return nil
}

func serialize(pstr string, peerID, infoHash [20]byte) []byte {
	buf := make([]byte, 68)
	buf[0] = 19
	ptr := 1
	ptr += copy(buf[ptr:], pstr)
	ptr += 8
	ptr += copy(buf[ptr:], infoHash[:])
	copy(buf[ptr:], peerID[:])

	return buf
}
