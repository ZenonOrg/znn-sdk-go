package embedded

import (
	"math/big"

	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/rpc/server"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

type AtomicSwapApi struct {
	client *server.Client
}

func NewAtomicSwapApi(client *server.Client) *AtomicSwapApi {
	return &AtomicSwapApi{
		client: client,
	}
}

// Contract calls
// Note: No RPC query methods yet - the node does not expose embedded.atomicSwap.* endpoints.

func (aa *AtomicSwapApi) CreateSwap(counterparty types.Address, btcTxHash []byte, expirationTime int64, amount *big.Int, tokenStandard types.ZenonTokenStandard) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.AtomicSwapContract,
		TokenStandard: tokenStandard,
		Amount:        amount,
		Data: definition.ABIAtomicSwap.PackMethodPanic(
			definition.CreateSwapMethodName,
			counterparty,
			btcTxHash,
			expirationTime,
		),
	}
}

func (aa *AtomicSwapApi) ClaimSwap(swapId types.Hash, blockHeader []byte, merkleProof []byte, txIndex uint32) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.AtomicSwapContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIAtomicSwap.PackMethodPanic(
			definition.ClaimSwapMethodName,
			swapId,
			blockHeader,
			merkleProof,
			txIndex,
		),
	}
}

func (aa *AtomicSwapApi) ReclaimSwap(swapId types.Hash) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.AtomicSwapContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIAtomicSwap.PackMethodPanic(
			definition.ReclaimSwapMethodName,
			swapId,
		),
	}
}
