package main

import (
	"bytes"
	"fmt"
	"net"
	"time"

	"github.com/brianliu-sysu/x-chain/core"
	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/brianliu-sysu/x-chain/network"
	"github.com/sirupsen/logrus"
)

func main() {
	localAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:888")
	localTransport := network.NewLocalTransport(localAddr)
	remoteAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:889")
	remoteTransport := network.NewLocalTransport(remoteAddr)

	go func() {
		for {
			if err := sendTransaction(localTransport, remoteAddr); err != nil {
				logrus.Errorf("failed to send transaction: %v", err)
			}
			time.Sleep(time.Second * 1)
		}
	}()

	err := localTransport.Connect(remoteTransport)
	if err != nil {
		fmt.Println(err)
	}

	opt := network.ServerOpt{
		Transports: []network.Transport{localTransport, remoteTransport},
		BlockTime:  time.Second * 10,
		PrivateKey: nil,
	}
	server := network.NewServer(opt)
	if err := server.Start(); err != nil {
		fmt.Println(err)
	}
}

func sendTransaction(transport network.Transport, remoteAddr net.Addr) error {
	tx := core.NewTransaction()
	privateKey := crypto.GeneratePrivateKey()
	tx.From = privateKey.PublicKey()
	tx.To = crypto.GeneratePrivateKey().PublicKey()
	tx.Amount = 100
	tx.Nonce = 1
	err := tx.Sign(privateKey)
	if err != nil {
		return fmt.Errorf("failed to sign transaction: %v", err)
	}

	buffer := &bytes.Buffer{}
	err = tx.Encode(core.NewGobTxEncoder(buffer))
	if err != nil {
		return fmt.Errorf("failed to encode transaction: %v", err)
	}

	message := network.NewMessage(network.MessageTypeTransaction, buffer.Bytes())
	bytes, err := message.Bytes()
	if err != nil {
		return fmt.Errorf("failed to get message bytes: %v", err)
	}
	return transport.SendMessage(remoteAddr, bytes)
}
