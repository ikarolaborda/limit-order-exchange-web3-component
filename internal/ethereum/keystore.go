package ethereum

import (
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
)

type KeyStore struct {
	ks      *keystore.KeyStore
	baseDir string
}

func NewKeyStore(baseDir string) (*KeyStore, error) {
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, err
	}

	ks := keystore.NewKeyStore(baseDir, keystore.StandardScryptN, keystore.StandardScryptP)

	return &KeyStore{
		ks:      ks,
		baseDir: baseDir,
	}, nil
}

func (k *KeyStore) CreateAccount(password string) (accounts.Account, error) {
	return k.ks.NewAccount(password)
}

func (k *KeyStore) GetAccount(address string) (accounts.Account, error) {
	addr := common.HexToAddress(address)
	for _, account := range k.ks.Accounts() {
		if account.Address == addr {
			return account, nil
		}
	}
	return accounts.Account{}, keystore.ErrNoMatch
}

func (k *KeyStore) Unlock(account accounts.Account, password string) error {
	return k.ks.Unlock(account, password)
}

func (k *KeyStore) Lock(address common.Address) error {
	return k.ks.Lock(address)
}

func (k *KeyStore) SignTx(account accounts.Account, tx interface{}, chainID interface{}) (interface{}, error) {
	return k.ks.SignTx(account, tx.(*interface{}), chainID.(*interface{}))
}

func (k *KeyStore) Accounts() []accounts.Account {
	return k.ks.Accounts()
}

func (k *KeyStore) RawKeyStore() *keystore.KeyStore {
	return k.ks
}

func (k *KeyStore) KeystorePath() string {
	return filepath.Clean(k.baseDir)
}
