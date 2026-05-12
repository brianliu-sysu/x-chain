package network

import (
	"fmt"
	"io"
	"os"
	"os/signal"
)

type ServerOpt struct {
	opts []Transport
}

type Server struct {
	opts []Transport
	quit chan struct{}
}

func NewServer(opts ...Transport) *Server {
	return &Server{
		opts: opts,
		quit: make(chan struct{}),
	}
}

func (s *Server) Start() error {
	if err := s.init(); err != nil {
		return err
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	select {
	case <-sig:
		close(s.quit)
		return nil
	case <-s.quit:
		return nil
	}
}

func (s *Server) init() error {
	for _, opt := range s.opts {
		go func(opt Transport) {
			for {
				select {
				case rpcData := <-opt.Consume():
					data := make([]byte, 1024)
					_, _ = io.ReadFull(rpcData.Payload, data)
					fmt.Println(rpcData.From, " : ", string(data))
				case <-s.quit:
					return
				}
			}
		}(opt)
	}
	return nil
}

func (s *Server) Stop() error {
	close(s.quit)
	return nil
}
