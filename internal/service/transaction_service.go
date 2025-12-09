package service

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ikarolaborda/web3-service/internal/domain"
	"github.com/ikarolaborda/web3-service/internal/ethereum"
)

type TransactionService interface {
	Send(ctx context.Context, req *domain.SendTransactionRequest) (*domain.SendTransactionResponse, error)
	GetStatus(ctx context.Context, txHash string) (*domain.TransactionStatus, error)
}

type transactionService struct {
	client   *ethereum.Client
	keystore *ethereum.KeyStore
}

func NewTransactionService(client *ethereum.Client, keystore *ethereum.KeyStore) TransactionService {
	return &transactionService{
		client:   client,
		keystore: keystore,
	}
}

func (s *transactionService) Send(ctx context.Context, req *domain.SendTransactionRequest) (*domain.SendTransactionResponse, error) {
	account, err := s.keystore.GetAccount(req.From)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	if err := s.keystore.Unlock(account, req.Password); err != nil {
		return nil, fmt.Errorf("failed to unlock account: %w", err)
	}
	defer s.keystore.Lock(account.Address)

	toAddress := common.HexToAddress(req.To)

	amount, ok := new(big.Float).SetString(req.Amount)
	if !ok {
		return nil, fmt.Errorf("invalid amount format")
	}
	weiFloat := new(big.Float).Mul(amount, big.NewFloat(params.Ether))
	weiInt, _ := weiFloat.Int(nil)

	nonce, err := s.client.PendingNonceAt(ctx, account.Address)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}

	gasPrice, err := s.client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}

	gasLimit := uint64(21000)

	tx := types.NewTransaction(nonce, toAddress, weiInt, gasLimit, gasPrice, nil)

	signedTx, err := s.keystore.RawKeyStore().SignTx(account, tx, s.client.ChainID())
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	if err := s.client.SendTransaction(ctx, signedTx); err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	return &domain.SendTransactionResponse{
		TransactionHash: signedTx.Hash().Hex(),
		From:            req.From,
		To:              req.To,
		Amount:          req.Amount,
		Status:          "pending",
	}, nil
}

func (s *transactionService) GetStatus(ctx context.Context, txHash string) (*domain.TransactionStatus, error) {
	hash := common.HexToHash(txHash)

	receipt, err := s.client.GetTransactionReceipt(ctx, hash)
	if err != nil {
		return &domain.TransactionStatus{
			TransactionHash: txHash,
			Status:          "pending",
		}, nil
	}

	currentBlock, err := s.client.GetBlockNumber(ctx)
	if err != nil {
		currentBlock = 0
	}

	status := "failed"
	if receipt.Status == 1 {
		status = "success"
	}

	confirmations := uint64(0)
	if currentBlock >= receipt.BlockNumber.Uint64() {
		confirmations = currentBlock - receipt.BlockNumber.Uint64() + 1
	}

	return &domain.TransactionStatus{
		TransactionHash: txHash,
		Status:          status,
		BlockNumber:     receipt.BlockNumber.Uint64(),
		Confirmations:   confirmations,
	}, nil
}
