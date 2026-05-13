package core

import (
	"fmt"

	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/brianliu-sysu/x-chain/types"
)

type Transaction struct {
	From      crypto.PublicKey
	To        crypto.PublicKey
	Data      []byte
	Value     uint64
	Amount    uint64
	Nonce     uint64 // used to prevent double spending
	Signature *crypto.Signature

	firstSeen int64

	hash types.Hash
}

func NewTransaction() *Transaction {
	return &Transaction{}
}

func (t *Transaction) Encode(enc Encoder[*Transaction]) error {
	return enc.Encode(t)
}

func (t *Transaction) Decode(dec Decoder[*Transaction]) error {
	return dec.Decode(t)
}

func (t *Transaction) Sign(privKey *crypto.PrivateKey) error {
	sig, err := privKey.Sign(t.Data)
	if err != nil {
		return err
	}
	t.Signature = sig
	return nil
}

func (t *Transaction) Verify() error {
	if t.Signature == nil {
		return fmt.Errorf("signature is nil")
	}
	if !t.Signature.Verify(t.From, t.Data) {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}

func (t *Transaction) Hash(hasher Hasher[*Transaction]) types.Hash {
	if t.hash.IsZero() {
		t.hash = hasher.Hash(t)
	}
	return t.hash
}

func (t *Transaction) FirstSeen() int64 {
	return t.firstSeen
}

func (t *Transaction) SetFirstSeen(firstSeen int64) {
	t.firstSeen = firstSeen
}
