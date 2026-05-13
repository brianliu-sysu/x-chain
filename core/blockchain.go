package core

import (
	"fmt"
	"sync"

	"github.com/sirupsen/logrus"
)

type Blockchain struct {
	lock   sync.RWMutex
	blocks []*Block

	storage   Storage[*Block]
	validator Validator[*Block]
}

func NewBlockchain(genesis *Block) *Blockchain {
	bc := &Blockchain{
		storage: NewMemoryStorage(NewBlockHasher()),
	}
	bc.validator = NewBlockValidator(bc)
	bc.addBlockWithoutValidation(genesis)
	return bc
}

func (bc *Blockchain) Height() uint64 {
	bc.lock.RLock()
	defer bc.lock.RUnlock()

	if len(bc.blocks) == 0 {
		return 0
	}
	return bc.blocks[len(bc.blocks)-1].Height
}

func (bc *Blockchain) GetHeader(height uint64) (*Header, error) {
	if height > bc.Height() {
		return nil, fmt.Errorf("given height(%v) is too high", height)
	}

	bc.lock.RLock()
	defer bc.lock.RUnlock()
	return bc.blocks[height].Header, nil
}

func (bc *Blockchain) LastBlock() *Block {
	bc.lock.RLock()
	defer bc.lock.RUnlock()

	if len(bc.blocks) == 0 {
		return nil
	}
	return bc.blocks[len(bc.blocks)-1]
}

func (bc *Blockchain) AddBlock(block *Block) error {
	if err := bc.validator.Validate(block); err != nil {
		return err
	}

	return bc.addBlockWithoutValidation(block)
}

func (bc *Blockchain) addBlockWithoutValidation(block *Block) error {
	bc.lock.Lock()
	bc.blocks = append(bc.blocks, block)
	bc.lock.Unlock()

	logrus.WithFields(logrus.Fields{}).Infof("added block %v", block.Hash(NewBlockHasher()))

	bc.storage.Put(block)
	return nil
}
