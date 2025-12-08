package domain

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type EthClient interface {
	BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error)
	SendTransaction(ctx context.Context, tx Tx) (string, error)
	GetFromAddress() string
}

type Tx struct {
	To    common.Address
	Value *big.Int
	Data  []byte
}
