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
		timer := time.NewTicker(time.Second * 1)
		for {
			select {
			case <-timer.C:
				localTransport.SendMessage(remoteAddr, []byte("hello world"))
			}
		}
	}()

	err := localTransport.Connect(remoteTransport)
	if err != nil {
		fmt.Println(err)
	}

	opts := []network.Transport{localTransport, remoteTransport}
	server := network.NewServer(opts...)
	if err := server.Start(); err != nil {
		fmt.Println(err)
	}
}
