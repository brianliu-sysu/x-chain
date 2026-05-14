package network

import (
	"bytes"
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
	Transports   []Transport
	BlockTime    time.Duration
	PrivateKey   *crypto.PrivateKey
	DecodeFunc   DecodeFunc
	RPCProcessor RPCProcessor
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

	if opts.DecodeFunc == nil {
		opts.DecodeFunc = DefaultDecodeFunc
	}

	s := &Server{
		ServerOpt:   opts,
		txPool:      NewTxPool(),
		blockTime:   opts.BlockTime,
		isValidator: opts.PrivateKey != nil,
		rpcChan:     make(chan RPC),
		quit:        make(chan struct{}),
	}

	if s.RPCProcessor == nil {
		s.RPCProcessor = s
	}
	return s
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
			data, err := s.DecodeFunc(rpc)
			if err != nil {
				logrus.Errorf("failed to decode message: %v", err)
			}
			if err := s.RPCProcessor.ProcessMessage(data); err != nil {
				logrus.Errorf("failed to process message: %v", err)
			}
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

func (s *Server) ProcessMessage(message *DecodeMessage) error {
	switch message.Data.(type) {
	case *core.Transaction:
		return s.ProcessTransaction(message.Data.(*core.Transaction))
	case *core.Block:
		return s.ProcessBlock(message.Data.(*core.Block))
	case nil:
		return nil
	default:
		return fmt.Errorf("unknown message type: %T", message.Data)
	}
}

func (s *Server) ProcessTransaction(tx *core.Transaction) error {
	if err := tx.Verify(); err != nil {
		return err
	}

	hash := tx.Hash(core.NewTransactionHasher())
	if s.txPool.HasTransaction(hash) {
		logrus.Infof("transaction already exists: %s", hash)
		return nil
	}

	if tx.FirstSeen() == 0 {
		tx.SetFirstSeen(time.Now().Unix())
	}

	go s.broadcastTxMessage(tx)

	if err := s.txPool.AddTransaction(tx); err != nil {
		return err
	}
	logrus.Infof("added transaction to pool: %s", hash)
	return nil
}

func (s *Server) ProcessBlock(block *core.Block) error {
	if err := block.Verify(); err != nil {
		return err
	}

	return nil
}

func (s *Server) ProcessPing() error {
	return nil
}

func (s *Server) ProcessPong() error {
	return nil
}

func (s *Server) broadcastTxMessage(tx *core.Transaction) error {
	buffer := &bytes.Buffer{}
	err := tx.Encode(core.NewGobTxEncoder(buffer))
	if err != nil {
		return fmt.Errorf("failed to encode transaction: %v", err)
	}
	message := NewMessage(MessageTypeTransaction, buffer.Bytes())
	data, err := message.Bytes()
	if err != nil {
		logrus.Warnf("failed to get message bytes: %v", err)
		return err
	}
	return s.BroadcastMessage(data)
}

func (s *Server) BroadcastMessage(data []byte) error {
	for _, tr := range s.Transports {
		if err := tr.BroadcastMessage(data); err != nil {
			logrus.Warnf("failed to broadcast message to %v: %v", tr.Addr(), err)
			return err
		}
	}
	return nil
}
