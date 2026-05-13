package core

import (
	"fmt"
	"io"

	"github.com/brianliu-sysu/x-chain/crypto"
)

type Transaction struct {
	From      *crypto.PublicKey
	To        *crypto.PublicKey
	Data      []byte
	Value     uint64
	Amount    uint64
	Nonce     uint64 // used to prevent double spending
	Signature *crypto.Signature
}

func NewTransaction() *Transaction {
	return &Transaction{}
}

func (t *Transaction) Encode(writer io.Writer) error {
	return nil
}

func (t *Transaction) Decode(reader io.Reader) error {
	return nil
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
	return t.Signature.Verify(t.Data, t.From)
}
