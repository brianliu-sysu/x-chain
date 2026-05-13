package core

import (
	"bytes"
	"testing"

	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/stretchr/testify/assert"
)

func TestTransaction(t *testing.T) {
	privateKey := crypto.GeneratePrivateKey()
	privateKeyTo := crypto.GeneratePrivateKey()

	tx := NewTransaction()
	tx.From = privateKey.PublicKey()
	tx.To = privateKeyTo.PublicKey()
	tx.Amount = 100
	tx.Nonce = 1
	tx.Data = []byte("hello world")

	err := tx.Sign(privateKey)
	assert.NoError(t, err)
	assert.Nil(t, tx.Verify())

	tx.Data = []byte("hello world 2")
	assert.NotNil(t, tx.Verify())
}

func TestTransactionEncodeAndDecode(t *testing.T) {
	privateKey := crypto.GeneratePrivateKey()
	privateKeyTo := crypto.GeneratePrivateKey()

	tx := NewTransaction()
	tx.From = privateKey.PublicKey()
	tx.To = privateKeyTo.PublicKey()
	tx.Amount = 100
	tx.Nonce = 1
	tx.Data = []byte("hello world")

	err := tx.Sign(privateKey)
	assert.NoError(t, err)

	writer := &bytes.Buffer{}
	enc := NewGobTxEncoder(writer)
	err = tx.Encode(enc)
	assert.NoError(t, err)

	dec := NewGobTxDecoder(writer)
	decoded := &Transaction{}
	err = decoded.Decode(dec)
	assert.NoError(t, err)
	assert.Equal(t, tx, decoded)
}
