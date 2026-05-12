package core

import (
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
	assert.True(t, tx.Verify())

	tx.Data = []byte("hello world 2")
	assert.False(t, tx.Verify())
}
