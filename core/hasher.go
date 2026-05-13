package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"

	"github.com/brianliu-sysu/x-chain/types"
)

type Hasher[T any] interface {
	Hash(data T) types.Hash
}

type BlockHasher struct {
}

func NewBlockHasher() *BlockHasher {
	return &BlockHasher{}
}

func (h *BlockHasher) Hash(b *Block) types.Hash {
	hash := sha256.New()
	hash.Write(b.Bytes())
	return types.Hash(hash.Sum(nil))
}

type TransactionHasher struct {
}

func NewTransactionHasher() *TransactionHasher {
	return &TransactionHasher{}
}

func (h *TransactionHasher) Hash(t *Transaction) types.Hash {
	buf := &bytes.Buffer{}
	binary.Write(buf, binary.BigEndian, t.From)
	binary.Write(buf, binary.BigEndian, t.To)
	binary.Write(buf, binary.BigEndian, t.Amount)
	binary.Write(buf, binary.BigEndian, t.Nonce)
	binary.Write(buf, binary.BigEndian, t.Data)
	binary.Write(buf, binary.BigEndian, t.Value)

	return types.Hash(sha256.Sum256(buf.Bytes()))
}
