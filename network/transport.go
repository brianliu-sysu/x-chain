package network

import "net"

type Transport interface {
	Consume() <-chan RPC
	SendMessage(net.Addr, []byte) error
	Connect(Transport) error
	Addr() net.Addr
}
