package ethclient

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"w3b-demo/internal/config"
	"w3b-demo/internal/domain"
)

type MultiEthClient struct {
	privateKey *ecdsa.PrivateKey
	clients    map[string]*ChainClient
	mu         sync.RWMutex
}

func NewMultiEthClient(privateKeyHex string, chains map[string]config.ChainConfig) (*MultiEthClient, error) {
	if len(privateKeyHex) == 66 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	m := &MultiEthClient{
		privateKey: privateKey,
		clients:    make(map[string]*ChainClient),
	}

	for name, cfg := range chains {
		client, err := ethclient.Dial(cfg.RpcUrl)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to %s (%s): %w", name, cfg.RpcUrl, err)
		}
		m.clients[name] = &ChainClient{
			client:     client,
			chainID:    big.NewInt(cfg.ChainID),
			privateKey: privateKey,
			fromAddr:   crypto.PubkeyToAddress(privateKey.PublicKey),
		}
	}
	return m, nil
}

func (m *MultiEthClient) GetClient(chainName string) (domain.EthClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if client, ok := m.clients[chainName]; ok {
		return client, nil
	}
	return nil, fmt.Errorf("unsupported chain: %s", chainName)
}

func (m *MultiEthClient) GetFromAddress() string {
	return crypto.PubkeyToAddress(m.privateKey.PublicKey).Hex()
}

type ChainClient struct {
	client     *ethclient.Client
	chainID    *big.Int
	privateKey *ecdsa.PrivateKey
	fromAddr   common.Address
}

func (c *ChainClient) BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error) {
	return c.client.BalanceAt(ctx, account, blockNumber)
}

func (c *ChainClient) SendTransaction(ctx context.Context, tx domain.Tx) (string, error) {
	nonce, err := c.client.PendingNonceAt(ctx, c.fromAddr)
	if err != nil {
		return "", err
	}

	gasLimit := uint64(21000)
	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", err
	}

	rawTx := types.NewTransaction(nonce, tx.To, tx.Value, gasLimit, gasPrice, tx.Data)
	signer := types.NewEIP155Signer(c.chainID)
	signedTx, err := types.SignTx(rawTx, signer, c.privateKey)
	if err != nil {
		return "", err
	}

	if err = c.client.SendTransaction(ctx, signedTx); err != nil {
		return "", err
	}
	return signedTx.Hash().Hex(), nil
}

func (c *ChainClient) GetFromAddress() string {
	return c.fromAddr.Hex()
}
