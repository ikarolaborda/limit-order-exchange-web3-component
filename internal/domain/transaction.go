package domain

type SendTransactionRequest struct {
	From     string `json:"from" binding:"required"`
	To       string `json:"to" binding:"required"`
	Amount   string `json:"amount" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type SendTransactionResponse struct {
	TransactionHash string `json:"transaction_hash"`
	From            string `json:"from"`
	To              string `json:"to"`
	Amount          string `json:"amount"`
	Status          string `json:"status"`
}

type TransactionReceipt struct {
	TransactionHash string `json:"transaction_hash"`
	BlockNumber     uint64 `json:"block_number"`
	From            string `json:"from"`
	To              string `json:"to"`
	Status          uint64 `json:"status"`
	GasUsed         uint64 `json:"gas_used"`
}

type TransactionStatus struct {
	TransactionHash string `json:"transaction_hash"`
	Status          string `json:"status"`
	BlockNumber     uint64 `json:"block_number,omitempty"`
	Confirmations   uint64 `json:"confirmations,omitempty"`
}
