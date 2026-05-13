package main

import (
	"fmt"
	"net"
	"time"

	"github.com/brianliu-sysu/x-chain/network"
)

func main() {
	localAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:888")
	localTransport := network.NewLocalTransport(localAddr)
	remoteAddr, _ := net.ResolveTCPAddr("", "127.0.0.1:889")
	remoteTransport := network.NewLocalTransport(remoteAddr)

	go func() {
		for {
			localTransport.SendMessage(remoteAddr, []byte("hello world"))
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
