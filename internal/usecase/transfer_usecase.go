package usecase

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"

	"w3b-demo/internal/domain"
	"w3b-demo/pkg/dto"
)

var (
	ErrInvalidValue        = errors.New("invalid value format")
	ErrValueMustBePositive = errors.New("value must be positive")
)

type TransferUsecase struct {
	multiClient EthClientProvider
}

type EthClientProvider interface {
	GetClient(chainName string) (domain.EthClient, error)
	GetFromAddress() string
}

func NewTransferUsecase(multiClient EthClientProvider) *TransferUsecase {
	return &TransferUsecase{multiClient: multiClient}
}

func (u *TransferUsecase) Execute(ctx context.Context, req dto.TransferRequest) (*dto.TransferResponse, error) {
	value := new(big.Int)
	if _, ok := value.SetString(req.Value, 10); !ok {
		return nil, ErrInvalidValue
	}
	if value.Sign() <= 0 {
		return nil, ErrValueMustBePositive
	}

	toAddr := common.HexToAddress(req.To)
	if toAddr == (common.Address{}) {
		return nil, errors.New("invalid 'to' address")
	}

	client, err := u.multiClient.GetClient(req.Chain)
	if err != nil {
		return nil, err
	}

	txHash, err := client.SendTransaction(ctx, domain.Tx{
		To:    toAddr,
		Value: value,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	return &dto.TransferResponse{
		TxHash: txHash,
		Chain:  req.Chain,
		From:   u.multiClient.GetFromAddress(),
		To:     req.To,
		Value:  req.Value,
	}, nil
}
