package network

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"net"

	"github.com/brianliu-sysu/x-chain/core"
)

type MessageType int

const (
	MessageTypeTransaction MessageType = iota
	MessageTypeBlock
	MessageTypePing
	MessageTypePong
)

type Message struct {
	MessageType MessageType
	Payload     []byte
}

func NewMessage(messageType MessageType, payload []byte) *Message {
	return &Message{
		MessageType: messageType,
		Payload:     payload,
	}
}

func (m *Message) Bytes() ([]byte, error) {
	buf := &bytes.Buffer{}
	err := gob.NewEncoder(buf).Encode(m)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type RPC struct {
	From    net.Addr
	Payload io.Reader
}

type DecodeMessage struct {
	From net.Addr
	Data any
}

type DecodeFunc func(RPC) (*DecodeMessage, error)

func DefaultDecodeFunc(rpc RPC) (*DecodeMessage, error) {
	message := Message{}
	err := gob.NewDecoder(rpc.Payload).Decode(&message)
	if err != nil {
		return nil, fmt.Errorf("failed to decode message: %v", err)
	}

	switch message.MessageType {
	case MessageTypeTransaction:
		tx := core.NewTransaction()
		err := tx.Decode(core.NewGobTxDecoder(bytes.NewReader(message.Payload)))
		if err != nil {
			return nil, fmt.Errorf("failed to decode transaction: %v", err)
		}
		return &DecodeMessage{
			From: rpc.From,
			Data: tx,
		}, nil
	case MessageTypeBlock:
		block := core.NewBlock(nil, nil)
		err := block.Decode(core.NewGobBlockDecoder(bytes.NewReader(message.Payload)))
		if err != nil {
			return nil, fmt.Errorf("failed to decode block: %v", err)
		}
		return &DecodeMessage{
			From: rpc.From,
			Data: block,
		}, nil
	case MessageTypePing:
		return &DecodeMessage{}, nil
	case MessageTypePong:
		return &DecodeMessage{}, nil
	default:
		return nil, fmt.Errorf("unknown message type: %d", message.MessageType)
	}
}

type RPCProcessor interface {
	ProcessMessage(message *DecodeMessage) error
}
