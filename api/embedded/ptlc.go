package embedded

import (
	"math/big"

	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/rpc/server"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

type PtlcApi struct {
	client *server.Client
}

func NewPtlcApi(client *server.Client) *PtlcApi {
	return &PtlcApi{
		client: client,
	}
}

// RPC queries

func (pa *PtlcApi) GetById(id types.Hash) (*definition.PtlcInfo, error) {
	ans := new(definition.PtlcInfo)
	if err := pa.client.Call(ans, "embedded.ptlc.getById", id.String()); err != nil {
		return nil, err
	}
	return ans, nil
}

func (pa *PtlcApi) GetProxyUnlockStatus(address types.Address) (bool, error) {
	var ans bool
	if err := pa.client.Call(&ans, "embedded.ptlc.getProxyUnlockStatus", address.String()); err != nil {
		return false, err
	}
	return ans, nil
}

// Contract calls

func (pa *PtlcApi) Create(pointLocked types.Address, expirationTime int64, pointLock []byte, amount *big.Int, tokenStandard types.ZenonTokenStandard) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.PtlcContract,
		TokenStandard: tokenStandard,
		Amount:        amount,
		Data: definition.ABIPtlc.PackMethodPanic(
			definition.CreatePtlcMethodName,
			pointLocked,
			expirationTime,
			pointLock,
		),
	}
}

func (pa *PtlcApi) Reclaim(id types.Hash) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.PtlcContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIPtlc.PackMethodPanic(
			definition.ReclaimPtlcMethodName,
			id,
		),
	}
}

func (pa *PtlcApi) Unlock(id types.Hash, scalar []byte) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.PtlcContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIPtlc.PackMethodPanic(
			definition.UnlockPtlcMethodName,
			id,
			scalar,
		),
	}
}

func (pa *PtlcApi) DenyProxyUnlock() *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.PtlcContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIPtlc.PackMethodPanic(
			definition.DenyPtlcProxyUnlockMethodName,
		),
	}
}

func (pa *PtlcApi) AllowProxyUnlock() *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.PtlcContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIPtlc.PackMethodPanic(
			definition.AllowPtlcProxyUnlockMethodName,
		),
	}
}
