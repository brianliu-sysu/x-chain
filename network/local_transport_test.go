package network

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocalTransport(t *testing.T) {
	localAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:8888")
	localTransport := NewLocalTransport(localAddr)

	remoteAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:8889")
	remoteTransport := NewLocalTransport(remoteAddr)

	err := localTransport.Connect(remoteTransport)
	if err != nil {
		t.Errorf("Connect failed: %v", err)
	}

	_, ok := localTransport.peers[remoteTransport.Addr()]
	assert.True(t, ok, "should be connected")

	assert.Equal(t, localTransport.addr.String(), "127.0.0.1:8888", "local address should match")

	err = localTransport.SendMessage(remoteAddr, []byte("hello world"))
	assert.NoError(t, err, "SendMessage should not error")

	receiveData, ok := <-remoteTransport.consumeChan
	assert.True(t, ok, "should receive message")
	readBuf := make([]byte, 1024)
	n, err := receiveData.Payload.Read(readBuf)
	assert.NoError(t, err, "read should not error")
	assert.Equal(t, string(readBuf[:n]), "hello world", "message should match")
}

func TestLocalTransportBroadcastMessage(t *testing.T) {
	localAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:8888")
	localTransport := NewLocalTransport(localAddr)

	remoteAddr1, _ := net.ResolveTCPAddr("", "127.0.0.1:8889")
	remoteTransport := NewLocalTransport(remoteAddr1)

	remoteAddr2, _ := net.ResolveTCPAddr("", "127.0.0.1:8890")
	remoteTransport2 := NewLocalTransport(remoteAddr2)

	err := localTransport.Connect(remoteTransport)
	assert.NoError(t, err)
	err = localTransport.Connect(remoteTransport2)
	assert.NoError(t, err)

	err = localTransport.BroadcastMessage([]byte("hello world"))
	assert.NoError(t, err)

	receiveData, ok := <-remoteTransport.consumeChan
	assert.True(t, ok, "should receive message")
	readBuf := make([]byte, 1024)
	n, err := receiveData.Payload.Read(readBuf)
	assert.NoError(t, err, "read should not error")
	assert.Equal(t, string(readBuf[:n]), "hello world", "message should match")

	receiveData, ok = <-remoteTransport2.consumeChan
	assert.True(t, ok, "should receive message")
	readBuf2 := make([]byte, 1024)
	n, err = receiveData.Payload.Read(readBuf2)
	assert.NoError(t, err, "read should not error")
	assert.Equal(t, string(readBuf[:n]), "hello world", "message should match")
}
