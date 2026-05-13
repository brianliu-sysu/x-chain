package core

import "fmt"

type Validator[T any] interface {
	Validate(value T) error
}

type BlockValidator struct {
	bc *Blockchain
}

func NewBlockValidator(bc *Blockchain) *BlockValidator {
	return &BlockValidator{bc: bc}
}

func (v *BlockValidator) Validate(block *Block) error {
	if block.Header.Height != v.bc.Height()+1 {
		return fmt.Errorf("invalid height: %d != %d", block.Header.Height, v.bc.Height()+1)
	}

	hasher := NewBlockHasher()
	if tip := v.bc.LastBlock(); tip == nil {
		if block.Header.PrevBlockHash.IsZero() {
			return fmt.Errorf("invalid prev block hash: %s", block.Header.PrevBlockHash)
		}
	} else if block.Header.PrevBlockHash != tip.Hash(hasher) {
		return fmt.Errorf("invalid prev block hash: %s != %s", block.Header.PrevBlockHash, tip.Hash(hasher))
	}

	return block.Verify()
}
