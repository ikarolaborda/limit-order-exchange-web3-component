package domain

import "math/big"

type Wallet struct {
	Address string `json:"address"`
}

type WalletBalance struct {
	Address string   `json:"address"`
	Balance *big.Int `json:"balance"`
	BalanceETH string `json:"balance_eth"`
}

type CreateWalletRequest struct {
	Password string `json:"password" binding:"required,min=8"`
}

type CreateWalletResponse struct {
	Address string `json:"address"`
	Message string `json:"message"`
}

type GetBalanceResponse struct {
	Address    string `json:"address"`
	BalanceWei string `json:"balance_wei"`
	BalanceETH string `json:"balance_eth"`
}
