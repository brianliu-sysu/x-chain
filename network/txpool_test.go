package network

import (
	"testing"
	"time"

	"github.com/brianliu-sysu/x-chain/core"
	"github.com/brianliu-sysu/x-chain/crypto"
	"github.com/stretchr/testify/assert"
)

func TestTxPool(t *testing.T) {
	txPool := NewTxPool()
	tx := core.NewTransaction()
	tx.From = crypto.GeneratePrivateKey().PublicKey()
	tx.To = crypto.GeneratePrivateKey().PublicKey()
	tx.Amount = 100
	tx.Nonce = 1
	tx.SetFirstSeen(time.Now().UnixNano() + int64(time.Second*10))
	err := tx.Sign(crypto.GeneratePrivateKey())
	assert.NoError(t, err)

	err = txPool.AddTransaction(tx)
	assert.NoError(t, err)
	assert.True(t, txPool.HasTransaction(tx.Hash(core.NewTransactionHasher())))

	// test duplicate transaction
	err = txPool.AddTransaction(tx)
	assert.Error(t, err)
	assert.True(t, txPool.HasTransaction(tx.Hash(core.NewTransactionHasher())))

	tx2 := core.NewTransaction()
	tx2.From = crypto.GeneratePrivateKey().PublicKey()
	tx2.To = crypto.GeneratePrivateKey().PublicKey()
	tx2.Amount = 200
	tx2.Nonce = 2
	tx2.SetFirstSeen(time.Now().UnixNano())

	err = txPool.AddTransaction(tx2)
	assert.NoError(t, err)
	assert.True(t, txPool.HasTransaction(tx2.Hash(core.NewTransactionHasher())))

	// test get all transactions
	txs := txPool.GetAllTransactions()
	assert.Equal(t, 2, len(txs))
	assert.Equal(t, tx2, txs[0])
	assert.Equal(t, tx, txs[1])

	// test remove transaction
	txPool.RemoveTransaction(tx.Hash(core.NewTransactionHasher()))
	assert.False(t, txPool.HasTransaction(tx.Hash(core.NewTransactionHasher())))
	assert.True(t, txPool.HasTransaction(tx2.Hash(core.NewTransactionHasher())))

	// test flush
	txPool.Flush()
	assert.Equal(t, 0, len(txPool.GetAllTransactions()))
}
