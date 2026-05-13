package network

import (
	"crypto"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/brianliu-sysu/x-chain/core"
	"github.com/sirupsen/logrus"
)

var defaultBlockTime = time.Second * 10

type ServerOpt struct {
	Transports []Transport
	BlockTime  time.Duration
	PrivateKey *crypto.PrivateKey
}

type Server struct {
	ServerOpt
	txPool      *TxPool
	blockTime   time.Duration
	isValidator bool
	rpcChan     chan RPC
	quit        chan struct{}
}

func NewServer(opts ServerOpt) *Server {
	if opts.BlockTime == 0 {
		opts.BlockTime = defaultBlockTime
	}

	return &Server{
		ServerOpt:   opts,
		txPool:      NewTxPool(),
		blockTime:   opts.BlockTime,
		isValidator: opts.PrivateKey != nil,
		rpcChan:     make(chan RPC),
		quit:        make(chan struct{}),
	}
}

func (s *Server) Start() error {
	if err := s.init(); err != nil {
		return err
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	timer := time.NewTicker(s.blockTime)
	defer timer.Stop()

	for {
		select {
		case rpc := <-s.rpcChan:
			fmt.Println(rpc.From, " : ", rpc.Payload)
		case <-sig:
			close(s.quit)
			return nil
		case <-s.quit:
			return nil
		case <-timer.C:
			if s.isValidator {
				if err := s.CreateBlock(); err != nil {
					logrus.Errorf("failed to create block: %v", err)
				}
			}
		}
	}

	logrus.Infof("server shutdown")
	return nil
}

func (s *Server) init() error {
	for _, opt := range s.Transports {
		go func(opt Transport) {
			for {
				select {
				case rpcData := <-opt.Consume():
					s.rpcChan <- rpcData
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

func (s *Server) CreateBlock() error {
	logrus.Infof("creating block")
	return nil
}

func (s *Server) handleTransactions(tx *core.Transaction) error {
	if err := tx.Verify(); err != nil {
		return err
	}

	hash := tx.Hash(core.NewTransactionHasher())
	if s.txPool.HasTransaction(hash) {
		logrus.Infof("transaction already exists: %s", hash)
		return nil
	}

	if err := s.txPool.AddTransaction(tx); err != nil {
		return err
	}
	logrus.Infof("added transaction to pool: %s", hash)
	return nil
}
