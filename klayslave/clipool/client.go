package clipool

import (
	"context"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum"
	ethcommon "github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/kaiachain/kaia"
	"github.com/kaiachain/kaia/api"
	"github.com/kaiachain/kaia/blockchain/types"
	kaiaclient "github.com/kaiachain/kaia/client"
	"github.com/kaiachain/kaia/common"
)

// ClientType represents the type of blockchain client
type ClientType int

const (
	ClientTypeKaia ClientType = iota
	ClientTypeEthereum
)

// ClientMux is a multiplexer that can work with different blockchain clients
type ClientMux struct {
	kaiaClient     *kaiaclient.Client
	ethereumClient *ethclient.Client
	clientType     ClientType
}

// NewClientMux creates a new client multiplexer
func NewClientMux(endpoint string, clientType ClientType) (*ClientMux, error) {
	kaiaClient, err := kaiaclient.Dial(endpoint)
	if err != nil {
		return nil, err
	}
	ethereumClient, err := ethclient.Dial(endpoint)
	if err != nil {
		return nil, err
	}
	return &ClientMux{
		kaiaClient:     kaiaClient,
		ethereumClient: ethereumClient,
		clientType:     clientType,
	}, nil
}

// GetClientType returns the current client type
func (m *ClientMux) GetClientType() ClientType {
	return m.clientType
}

// ChainID implements Client interface
func (m *ClientMux) ChainID(ctx context.Context) (*big.Int, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.ChainID(ctx)
	case ClientTypeEthereum:
		return m.ethereumClient.ChainID(ctx)
	default:
		return nil, ErrNoClientSet
	}
}

// NonceAt implements Client interface
func (m *ClientMux) NonceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (uint64, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.NonceAt(ctx, account, blockNumber)
	case ClientTypeEthereum:
		return m.ethereumClient.NonceAt(ctx, ethcommon.Address(account), blockNumber)
	}
	return 0, ErrNoClientSet
}

// SendRawTransaction implements Client interface
func (m *ClientMux) SendRawTransaction(ctx context.Context, tx any) (common.Hash, error) {
	switch m.clientType {
	case ClientTypeKaia:
		kaiaTx := tx.(*types.Transaction)
		return m.kaiaClient.SendRawTransaction(ctx, kaiaTx)
	case ClientTypeEthereum:
		ethTx := tx.(*ethtypes.Transaction)
		err := m.ethereumClient.SendTransaction(ctx, ethTx)
		return common.Hash(ethTx.Hash()), err
	default:
		return common.Hash{}, ErrNoClientSet
	}
}

func (m *ClientMux) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.SendTransaction(ctx, tx)
	case ClientTypeEthereum:
		panic("not implemented")
	}
	return ErrNoClientSet
}

// BalanceAt implements Client interface
func (m *ClientMux) BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.BalanceAt(ctx, account, blockNumber)
	case ClientTypeEthereum:
		return m.ethereumClient.BalanceAt(ctx, ethcommon.Address(account), blockNumber)
	}
	return nil, ErrNoClientSet
}

// BlockNumber implements Client interface
func (m *ClientMux) BlockNumber(ctx context.Context) (*big.Int, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.BlockNumber(ctx)
	case ClientTypeEthereum:
		blockNumber, err := m.ethereumClient.BlockNumber(ctx)
		if err != nil {
			return nil, err
		}
		return big.NewInt(int64(blockNumber)), nil
	}
	return nil, ErrNoClientSet
}

// BlockByNumber implements Client interface
func (m *ClientMux) BlockByNumber(ctx context.Context, blockNumber *big.Int) (*types.Block, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.BlockByNumber(ctx, blockNumber)
	case ClientTypeEthereum:
		ethBlock, err := m.ethereumClient.BlockByNumber(ctx, blockNumber)
		if err != nil {
			return nil, err
		}
		kaiaBlock := convertEthBlockToKaiaBlock(ethBlock)
		return kaiaBlock, nil
	}
	return nil, ErrNoClientSet
}

// BlockByHash implements Client interface
func (m *ClientMux) BlockByHash(ctx context.Context, hash common.Hash) (*types.Block, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.BlockByHash(ctx, hash)
	case ClientTypeEthereum:
		ethBlock, err := m.ethereumClient.BlockByHash(ctx, ethcommon.Hash(hash))
		if err != nil {
			return nil, err
		}
		kaiaBlock := convertEthBlockToKaiaBlock(ethBlock)
		return kaiaBlock, nil
	}
	return nil, ErrNoClientSet
}

// TransactionReceipt implements Client interface
func (m *ClientMux) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.TransactionReceipt(ctx, txHash)
	case ClientTypeEthereum:
		ethReceipt, err := m.ethereumClient.TransactionReceipt(ctx, ethcommon.Hash(txHash))
		if err != nil {
			return nil, err
		}
		kaiaReceipt := convertEthReceiptToKaiaReceipt(ethReceipt)
		return kaiaReceipt, nil
	}
	return nil, ErrNoClientSet
}

// TransactionReceiptRpcOutput implements Client interface
func (m *ClientMux) TransactionReceiptRpcOutput(ctx context.Context, txHash common.Hash) (map[string]interface{}, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.TransactionReceiptRpcOutput(ctx, txHash)
	case ClientTypeEthereum:
		// For Ethereum, we need to convert the receipt to RPC output format
		ethReceipt, err := m.ethereumClient.TransactionReceipt(ctx, ethcommon.Hash(txHash))
		if err != nil {
			return nil, err
		}
		// Convert to map format similar to Kaia's RPC output
		result := map[string]interface{}{
			"transactionHash":   ethReceipt.TxHash.Hex(),
			"transactionIndex":  ethReceipt.TransactionIndex,
			"blockHash":         ethReceipt.BlockHash.Hex(),
			"blockNumber":       ethReceipt.BlockNumber,
			"cumulativeGasUsed": ethReceipt.CumulativeGasUsed,
			"gasUsed":           ethReceipt.GasUsed,
			"contractAddress":   ethReceipt.ContractAddress.Hex(),
			"logs":              ethReceipt.Logs,
			"status":            ethReceipt.Status,
		}
		return result, nil
	}
	return nil, ErrNoClientSet
}

// TransactionByHash implements Client interface
func (m *ClientMux) TransactionByHash(ctx context.Context, txHash any) (any, bool, error) {
	switch m.clientType {
	case ClientTypeKaia:
		kaiaTxHash := txHash.(common.Hash)
		return m.kaiaClient.TransactionByHash(ctx, kaiaTxHash)
	case ClientTypeEthereum:
		ethTxHash := txHash.(ethcommon.Hash)
		return m.ethereumClient.TransactionByHash(ctx, ethTxHash)
	}
	return nil, false, ErrNoClientSet
}

// CodeAt implements Client interface
func (m *ClientMux) CodeAt(ctx context.Context, account common.Address, blockNumber *big.Int) ([]byte, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.CodeAt(ctx, account, blockNumber)
	case ClientTypeEthereum:
		return m.ethereumClient.CodeAt(ctx, ethcommon.Address(account), blockNumber)
	}
	return nil, ErrNoClientSet
}

// StorageAt implements Client interface
func (m *ClientMux) StorageAt(ctx context.Context, account common.Address, key common.Hash, blockNumber *big.Int) ([]byte, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.StorageAt(ctx, account, key, blockNumber)
	case ClientTypeEthereum:
		return m.ethereumClient.StorageAt(ctx, ethcommon.Address(account), ethcommon.Hash(key), blockNumber)
	}
	return nil, ErrNoClientSet
}

// CallContract implements Client interface
func (m *ClientMux) CallContract(ctx context.Context, msg kaia.CallMsg, blockNumber *big.Int) ([]byte, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.CallContract(ctx, msg, blockNumber)
	case ClientTypeEthereum:
		ethMsg := convertKaiaCallMsgToEthCallMsg(msg)
		return m.ethereumClient.CallContract(ctx, ethMsg, blockNumber)
	}
	return nil, ErrNoClientSet
}

// PendingCallContract implements Client interface
func (m *ClientMux) PendingCallContract(ctx context.Context, msg kaia.CallMsg) ([]byte, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.PendingCallContract(ctx, msg)
	case ClientTypeEthereum:
		ethMsg := convertKaiaCallMsgToEthCallMsg(msg)
		return m.ethereumClient.PendingCallContract(ctx, ethMsg)
	}
	return nil, ErrNoClientSet
}

func (m *ClientMux) PendingCodeAt(ctx context.Context, account common.Address) ([]byte, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.PendingCodeAt(ctx, account)
	case ClientTypeEthereum:
		return m.ethereumClient.PendingCodeAt(ctx, ethcommon.Address(account))
	}
	return nil, ErrNoClientSet
}

func (m *ClientMux) PendingNonceAt(ctx context.Context, account common.Address) (uint64, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.PendingNonceAt(ctx, account)
	case ClientTypeEthereum:
		return m.ethereumClient.PendingNonceAt(ctx, ethcommon.Address(account))
	}
	return 0, ErrNoClientSet
}

func (m *ClientMux) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.SuggestGasPrice(ctx)
	case ClientTypeEthereum:
		return m.ethereumClient.SuggestGasPrice(ctx)
	}
	return nil, ErrNoClientSet
}

func (m *ClientMux) EstimateGas(ctx context.Context, msg kaia.CallMsg) (uint64, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.EstimateGas(ctx, msg)
	case ClientTypeEthereum:
		ethMsg := convertKaiaCallMsgToEthCallMsg(msg)
		return m.ethereumClient.EstimateGas(ctx, ethMsg)
	}
	return 0, ErrNoClientSet
}

func (m *ClientMux) FilterLogs(ctx context.Context, query kaia.FilterQuery) ([]types.Log, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.FilterLogs(ctx, query)
	case ClientTypeEthereum:
		ethQuery := convertKaiaFilterQueryToEthFilterQuery(query)
		ethLogs, err := m.ethereumClient.FilterLogs(ctx, ethQuery)
		if err != nil {
			return nil, err
		}
		kaiaLogs := make([]types.Log, len(ethLogs))
		for i, ethLog := range ethLogs {
			kaiaLogs[i] = *convertEthLogToKaiaLog(&ethLog)
		}
		return kaiaLogs, nil
	}
	return nil, ErrNoClientSet
}

func (m *ClientMux) SubscribeFilterLogs(ctx context.Context, query kaia.FilterQuery, ch chan<- types.Log) (kaia.Subscription, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.SubscribeFilterLogs(ctx, query, ch)
	case ClientTypeEthereum:
		ethQuery := convertKaiaFilterQueryToEthFilterQuery(query)
		ethCh := make(chan ethtypes.Log)
		sub, err := m.ethereumClient.SubscribeFilterLogs(ctx, ethQuery, ethCh)
		if err != nil {
			return nil, err
		}
		// Convert logs from eth to kaia format
		go func() {
			for ethLog := range ethCh {
				kaiaLog := convertEthLogToKaiaLog(&ethLog)
				ch <- *kaiaLog
			}
		}()
		return sub, nil
	}
	return nil, ErrNoClientSet
}

// UnlockAccount implements Client interface
func (m *ClientMux) UnlockAccount(ctx context.Context, account common.Address, password string, time uint) (bool, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.UnlockAccount(ctx, account, password, time)
	case ClientTypeEthereum:
		panic("not implemented") // only used in transferUnsignedTx
	}
	return false, ErrNoClientSet
}

// CreateAccessList implements Client interface
func (m *ClientMux) CreateAccessList(ctx context.Context, msg kaia.CallMsg) (*types.AccessList, uint64, string, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.CreateAccessList(ctx, msg)
	case ClientTypeEthereum:
		panic("not implemented")
	}
	return nil, 0, "", ErrNoClientSet
}

// SendUnsignedTransaction implements Client interface
func (m *ClientMux) SendUnsignedTransaction(ctx context.Context, unsignedTx api.SendTxArgs) (common.Hash, error) {
	switch m.clientType {
	case ClientTypeKaia:
		return m.kaiaClient.SendUnsignedTransaction(ctx, unsignedTx)
	case ClientTypeEthereum:
		panic("not implemented") // not used
	}
	return common.Hash{}, ErrNoClientSet
}

func (m *ClientMux) Close() {
	switch m.clientType {
	case ClientTypeKaia:
		m.kaiaClient.Close()
	case ClientTypeEthereum:
		m.ethereumClient.Close()
	}
}

func convertEthBlockToKaiaBlock(ethBlock *ethtypes.Block) *types.Block {
	kaiaBlock := types.NewBlockWithHeader(&types.Header{
		Number:      new(big.Int).SetUint64(ethBlock.NumberU64()),
		ParentHash:  common.Hash(ethBlock.ParentHash()),
		Time:        new(big.Int).SetUint64(ethBlock.Time()),
		GasUsed:     ethBlock.GasUsed(),
		Bloom:       types.Bloom(ethBlock.Bloom()),
		TxHash:      common.Hash(ethBlock.TxHash()),
		ReceiptHash: common.Hash(ethBlock.ReceiptHash()),
		Extra:       ethBlock.Extra(),
	})
	return kaiaBlock
}

func convertEthReceiptToKaiaReceipt(ethReceipt *ethtypes.Receipt) *types.Receipt {
	return &types.Receipt{
		Status:          uint(ethReceipt.Status),
		Bloom:           types.Bloom(ethReceipt.Bloom),
		Logs:            convertEthLogsToKaiaLogs(ethReceipt.Logs),
		TxHash:          common.Hash(ethReceipt.TxHash),
		ContractAddress: common.Address(ethReceipt.ContractAddress),
		GasUsed:         ethReceipt.GasUsed,
	}
}

func convertEthLogsToKaiaLogs(ethLogs []*ethtypes.Log) []*types.Log {
	kaiaLogs := make([]*types.Log, len(ethLogs))
	for i, ethLog := range ethLogs {
		kaiaLogs[i] = convertEthLogToKaiaLog(ethLog)
	}
	return kaiaLogs
}

func convertEthLogToKaiaLog(ethLog *ethtypes.Log) *types.Log {
	kaiaTopics := make([]common.Hash, len(ethLog.Topics))
	for j, topic := range ethLog.Topics {
		kaiaTopics[j] = common.Hash(topic)
	}
	kaiaLog := &types.Log{
		Address:     common.Address(ethLog.Address),
		Topics:      kaiaTopics,
		Data:        ethLog.Data,
		BlockNumber: ethLog.BlockNumber,
		TxHash:      common.Hash(ethLog.TxHash),
		TxIndex:     ethLog.TxIndex,
		BlockHash:   common.Hash(ethLog.BlockHash),
		Index:       ethLog.Index,
		Removed:     ethLog.Removed,
	}
	return kaiaLog
}

func convertKaiaCallMsgToEthCallMsg(kaiaCallMsg kaia.CallMsg) ethereum.CallMsg {
	var to *ethcommon.Address
	if kaiaCallMsg.To != nil {
		ethTo := ethcommon.Address(*kaiaCallMsg.To)
		to = &ethTo
	}
	ethCallMsg := ethereum.CallMsg{
		From:     ethcommon.Address(kaiaCallMsg.From),
		To:       to,
		Data:     kaiaCallMsg.Data,
		Gas:      kaiaCallMsg.Gas,
		GasPrice: kaiaCallMsg.GasPrice,
	}
	return ethCallMsg
}

func convertKaiaFilterQueryToEthFilterQuery(query kaia.FilterQuery) ethereum.FilterQuery {
	var addresses []ethcommon.Address
	for _, addr := range query.Addresses {
		addresses = append(addresses, ethcommon.Address(addr))
	}

	var topics [][]ethcommon.Hash
	for _, topicGroup := range query.Topics {
		var ethTopicGroup []ethcommon.Hash
		for _, topic := range topicGroup {
			ethTopicGroup = append(ethTopicGroup, ethcommon.Hash(topic))
		}
		topics = append(topics, ethTopicGroup)
	}

	ethQuery := ethereum.FilterQuery{
		BlockHash: (*ethcommon.Hash)(query.BlockHash),
		FromBlock: query.FromBlock,
		ToBlock:   query.ToBlock,
		Addresses: addresses,
		Topics:    topics,
	}
	return ethQuery
}

func convertEthCallMsgToKaiaCallMsg(ethCallMsg *ethereum.CallMsg) kaia.CallMsg {
	var to *common.Address
	if ethCallMsg.To != nil {
		kaiaTo := common.Address(*ethCallMsg.To)
		to = &kaiaTo
	}
	kaiaCallMsg := kaia.CallMsg{
		From:     common.Address(ethCallMsg.From),
		To:       to,
		Data:     ethCallMsg.Data,
		Gas:      ethCallMsg.Gas,
		GasPrice: ethCallMsg.GasPrice,
	}
	return kaiaCallMsg
}

// Error definitions
var ErrNoClientSet = errors.New("no client set in multiplexer")
