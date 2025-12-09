package ethereum

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ikarolaborda/web3-service/internal/config"
)

type Client struct {
	eth     *ethclient.Client
	chainID *big.Int
}

func NewClient(cfg *config.EthereumConfig) (*Client, error) {
	client, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, err
	}

	return &Client{
		eth:     client,
		chainID: big.NewInt(cfg.ChainID),
	}, nil
}

func (c *Client) Close() {
	c.eth.Close()
}

func (c *Client) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)
	return c.eth.BalanceAt(ctx, addr, nil)
}

func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	return c.eth.BlockNumber(ctx)
}

func (c *Client) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	return c.eth.SendTransaction(ctx, tx)
}

func (c *Client) GetTransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	return c.eth.TransactionReceipt(ctx, txHash)
}

func (c *Client) PendingNonceAt(ctx context.Context, address common.Address) (uint64, error) {
	return c.eth.PendingNonceAt(ctx, address)
}

func (c *Client) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	return c.eth.SuggestGasPrice(ctx)
}

func (c *Client) ChainID() *big.Int {
	return c.chainID
}

func (c *Client) RawClient() *ethclient.Client {
	return c.eth
}
