package core

import (
	"testing"
	"time"

	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/brianliu-sysu/x-chain/types"
	"github.com/stretchr/testify/assert"
)

func TestBlockchain(t *testing.T) {
	privateKey := crypto.GeneratePrivateKey()
	publicKey := privateKey.PublicKey()
	genesis := NewBlock(
		&Header{
			Version:       1,
			Height:        0,
			PrevBlockHash: types.RandomHash(),
			RootHash:      types.RandomHash(),
			Timestamp:     time.Now().Unix(),
		},
		[]Transaction{},
	)
	genesis.Validator = publicKey
	genesis.Sign(privateKey)
	bc := NewBlockchain(genesis)
	assert.Equal(t, uint64(0), bc.Height())
	assert.Equal(t, genesis, bc.LastBlock())

	for i := range 10 {
		block := NewBlock(
			&Header{
				Version:       1,
				Height:        uint64(i + 1),
				PrevBlockHash: bc.LastBlock().Hash(NewBlockHasher()),
				RootHash:      types.RandomHash(),
				Timestamp:     time.Now().Unix(),
			},
			[]Transaction{},
		)
		block.Validator = publicKey
		block.Sign(privateKey)
		err := bc.AddBlock(block)
		assert.NoError(t, err)
		assert.Equal(t, uint64(i+1), bc.Height())
		assert.Equal(t, block, bc.LastBlock())
	}

	// test invalid block
	block := NewBlock(
		&Header{
			Version:       1,
			Height:        3,
			PrevBlockHash: genesis.Hash(NewBlockHasher()),
			RootHash:      types.RandomHash(),
			Timestamp:     time.Now().Unix(),
		},
		[]Transaction{},
	)
	block.Validator = publicKey
	block.Sign(privateKey)
	err := bc.AddBlock(block)
	assert.Error(t, err)

	// test invalid sign
	block = NewBlock(
		&Header{
			Version:       1,
			Height:        2,
			PrevBlockHash: genesis.Hash(NewBlockHasher()),
			RootHash:      types.RandomHash(),
			Timestamp:     time.Now().Unix(),
		},
		[]Transaction{},
	)
	block.Validator = publicKey
	block.Sign(privateKey)
	block.Version = 2
	err = bc.AddBlock(block)
	assert.Error(t, err)
}
