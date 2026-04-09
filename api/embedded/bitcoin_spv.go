package embedded

import (
	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/rpc/server"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

type BitcoinSpvApi struct {
	client *server.Client
}

func NewBitcoinSpvApi(client *server.Client) *BitcoinSpvApi {
	return &BitcoinSpvApi{
		client: client,
	}
}

// Contract calls
// Note: No RPC query methods yet - the node does not expose embedded.bitcoinSpv.* endpoints.

func (ba *BitcoinSpvApi) SubmitHeaders(headers []byte) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.BitcoinSpvContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIBitcoinSpv.PackMethodPanic(
			definition.SubmitHeadersMethodName,
			headers,
		),
	}
}

func (ba *BitcoinSpvApi) VerifyTransaction(txHash []byte, blockHeight uint64, merkleProof []byte, txIndex uint32) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.BitcoinSpvContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIBitcoinSpv.PackMethodPanic(
			definition.VerifyTransactionMethodName,
			txHash,
			blockHeight,
			merkleProof,
			txIndex,
		),
	}
}
