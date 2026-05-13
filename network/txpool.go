package network

import (
	"fmt"
	"sort"

	"github.com/brianliu-sysu/x-chain/core"
	"github.com/brianliu-sysu/x-chain/types"
)

type TxMapSorter struct {
	transactions []*core.Transaction
}

func NewTxMapSorter(transactions map[types.Hash]*core.Transaction) *TxMapSorter {
	txs := make([]*core.Transaction, 0, len(transactions))
	for _, transaction := range transactions {
		txs = append(txs, transaction)
	}
	sort.Slice(txs, func(i, j int) bool {
		return txs[i].FirstSeen() < txs[j].FirstSeen()
	})
	return &TxMapSorter{
		transactions: txs,
	}
}

type TxPool struct {
	transactions map[types.Hash]*core.Transaction
}

func NewTxPool() *TxPool {
	return &TxPool{
		transactions: make(map[types.Hash]*core.Transaction),
	}
}

func (tp *TxPool) AddTransaction(transaction *core.Transaction) error {
	if tp.HasTransaction(transaction.Hash(core.NewTransactionHasher())) {
		return fmt.Errorf("transaction already exists")
	}

	tp.transactions[transaction.Hash(core.NewTransactionHasher())] = transaction
	return nil
}

func (tp *TxPool) GetTransaction(hash types.Hash) (*core.Transaction, error) {
	transaction, ok := tp.transactions[hash]
	if !ok {
		return nil, fmt.Errorf("transaction not found")
	}
	return transaction, nil
}

func (tp *TxPool) RemoveTransaction(hash types.Hash) {
	delete(tp.transactions, hash)
}

func (tp *TxPool) GetAllTransactions() []*core.Transaction {
	return NewTxMapSorter(tp.transactions).transactions
}

func (tp *TxPool) HasTransaction(hash types.Hash) bool {
	_, ok := tp.transactions[hash]
	return ok
}

func (tp *TxPool) Flush() {
	tp.transactions = make(map[types.Hash]*core.Transaction)
}
