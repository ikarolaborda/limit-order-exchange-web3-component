package service

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/params"
	"github.com/ikarolaborda/web3-service/internal/domain"
	"github.com/ikarolaborda/web3-service/internal/ethereum"
)

type WalletService interface {
	Create(ctx context.Context, password string) (*domain.CreateWalletResponse, error)
	GetBalance(ctx context.Context, address string) (*domain.GetBalanceResponse, error)
	ListWallets(ctx context.Context) ([]string, error)
}

type walletService struct {
	client   *ethereum.Client
	keystore *ethereum.KeyStore
}

func NewWalletService(client *ethereum.Client, keystore *ethereum.KeyStore) WalletService {
	return &walletService{
		client:   client,
		keystore: keystore,
	}
}

func (s *walletService) Create(ctx context.Context, password string) (*domain.CreateWalletResponse, error) {
	account, err := s.keystore.CreateAccount(password)
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return &domain.CreateWalletResponse{
		Address: account.Address.Hex(),
		Message: "Wallet created successfully. Store your password securely.",
	}, nil
}

func (s *walletService) GetBalance(ctx context.Context, address string) (*domain.GetBalanceResponse, error) {
	balance, err := s.client.GetBalance(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return &domain.GetBalanceResponse{
		Address:    address,
		BalanceWei: balance.String(),
		BalanceETH: weiToEther(balance),
	}, nil
}

func (s *walletService) ListWallets(ctx context.Context) ([]string, error) {
	accounts := s.keystore.Accounts()
	addresses := make([]string, len(accounts))
	for i, account := range accounts {
		addresses[i] = account.Address.Hex()
	}
	return addresses, nil
}

func weiToEther(wei *big.Int) string {
	if wei == nil {
		return "0"
	}
	fbal := new(big.Float).SetInt(wei)
	ethValue := new(big.Float).Quo(fbal, big.NewFloat(params.Ether))
	return ethValue.Text('f', 18)
}
