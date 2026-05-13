package core

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/brianliu-sysu/x-chain/types"
)

type Header struct {
	Version       uint32
	PrevBlockHash types.Hash
	RootHash      types.Hash
	Height        uint64
	Timestamp     int64
}

func (h *Header) Bytes() []byte {
	buf := &bytes.Buffer{}
	enc := gob.NewEncoder(buf)
	err := enc.Encode(h)
	if err != nil {
		panic(err)
	}
	return buf.Bytes()
}

type Block struct {
	*Header
	Transactions []Transaction

	Validator crypto.PublicKey
	Signature *crypto.Signature

	hash types.Hash
}

func NewBlock(header *Header, transactions []Transaction) *Block {
	return &Block{
		Header:       header,
		Transactions: transactions,
	}
}

func (b *Block) Encode(enc Encoder[*Block]) error {
	return enc.Encode(b)
}

func (b *Block) Decode(dec Decoder[*Block]) error {
	return dec.Decode(b)
}

func (b *Block) Hash(hasher Hasher[*Block]) types.Hash {
	if b.hash.IsZero() {
		b.hash = hasher.Hash(b)
	}
	return b.hash
}

func (b *Block) Sign(privKey *crypto.PrivateKey) error {
	sig, err := privKey.Sign(b.Bytes())
	if err != nil {
		return err
	}
	b.Validator = privKey.PublicKey()
	b.Signature = sig
	return nil
}

func (b *Block) Verify() error {
	if b.Signature == nil {
		return fmt.Errorf("signature is nil")
	}
	if !b.Signature.Verify(b.Validator, b.Bytes()) {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}
