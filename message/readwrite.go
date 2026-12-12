// Package message reads/writes message from/to peer connection.
package message

import (
	"encoding/binary"
	"fmt"
	"io"
)

type MessageID uint8

const (
	MsgChoke MessageID = iota
	MsgUnchoke
	MsgInterested
	MsgNotInterested
	MsgHave
	MsgBitfield
	MsgRequest
	MsgPiece
	MsgCancel
)

type Message struct {
	ID      MessageID
	Payload []byte
}

func Read(r io.Reader) (*Message, error) {
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(r, lengthBuf); err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(lengthBuf)
	if length == 0 {
		return nil, nil // Keep-alive message
	}

	messageBuf := make([]byte, length)
	if _, err := io.ReadFull(r, messageBuf); err != nil {
		return nil, err
	}
	return &Message{
		ID:      MessageID(messageBuf[0]),
		Payload: messageBuf[1:],
	}, nil
}

func Write(w io.Writer, msg *Message) error {
	length := uint32(len(msg.Payload) + 1)
	buf := make([]byte, length+4)
	binary.BigEndian.PutUint32(buf[:4], length)
	buf[4] = byte(msg.ID)
	copy(buf[5:], msg.Payload)

	if _, err := w.Write(buf); err != nil {
		return err
	}
	return nil
}

func ParseHave(msg *Message) (int, error) {
	if msg.ID != MsgHave || len(msg.Payload) != 4 {
		return 0, fmt.Errorf("invalid Have message")
	}
	return int(binary.BigEndian.Uint32(msg.Payload)), nil
}
