package network

import (
	"bytes"
	"fmt"
	"net"
	"sync"
)

var ErrPeerNotFound = fmt.Errorf("peer not found")

type LocalTransport struct {
	addr        net.Addr
	consumeChan chan RPC
	lock        sync.RWMutex
	peers       map[net.Addr]*LocalTransport
}

func NewLocalTransport(addr net.Addr) *LocalTransport {
	return &LocalTransport{
		addr:        addr,
		consumeChan: make(chan RPC, 1024),
		peers:       make(map[net.Addr]*LocalTransport),
	}
}

func (t *LocalTransport) Consume() <-chan RPC {
	return t.consumeChan
}

func (t *LocalTransport) SendMessage(to net.Addr, data []byte) error {
	t.lock.RLock()
	defer t.lock.RUnlock()

	if to.String() == "" {
		return nil
	}

	if _, ok := t.peers[to]; !ok {
		return ErrPeerNotFound
	}

	t.peers[to].consumeChan <- RPC{
		From:    t.addr,
		Payload: bytes.NewReader(data),
	}
	return nil
}

func (t *LocalTransport) Addr() net.Addr {
	return t.addr
}

func (t *LocalTransport) Connect(tr Transport) error {
	peerAddr := tr.Addr()
	if _, ok := t.peers[peerAddr]; ok {
		return ErrPeerNotFound
	}

	t.lock.Lock()
	defer t.lock.Unlock()
	t.peers[peerAddr] = tr.(*LocalTransport)
	return nil
}

func (t *LocalTransport) BroadcastMessage(data []byte) error {
	for _, peer := range t.peers {
		t.SendMessage(peer.addr, data)
	}
	return nil
}
