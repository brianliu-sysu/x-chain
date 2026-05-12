package network

import (
	"net"
	"io"
)

type RPC struct {
	From net.Addr
	Payload io.Reader
}
