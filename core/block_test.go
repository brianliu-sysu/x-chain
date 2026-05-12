package core

import (
	"bytes"
	"testing"
	"time"

	"github.com/brianliu-sysu/x-chain/types"
	"github.com/stretchr/testify/assert"
)

func TestBlock(t *testing.T) {
	b := &Block{
		Header: &Header{
			Version:       1,
			Height:        0,
			PrevBlockHash: types.RandomHash(),
			RootHash:      types.RandomHash(),
			Timestamp:     time.Now().Unix(),
		},
		Transactions: nil,
	}

	writer := &bytes.Buffer{}
	enc := NewGobBlockEncoder(writer)
	err := b.Encode(enc)
	assert.Nil(t, err, "should be nil")

	dec := NewGobBlockDecoder(writer)
	decoded := &Block{}
	err = decoded.Decode(dec)
	assert.Nil(t, err, "should be nil")
	assert.Equal(t, b, decoded, "should be equal")
}
