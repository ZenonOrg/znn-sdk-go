package embedded

import (
	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/rpc/server"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

type GovernanceApi struct {
	client *server.Client
}

func NewGovernanceApi(client *server.Client) *GovernanceApi {
	return &GovernanceApi{
		client: client,
	}
}

// Contract calls
// Note: No RPC query methods yet - the node does not expose embedded.governance.* endpoints.

func (ga *GovernanceApi) CreateProposal(title, description, url string, votingPeriod uint64) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.GovernanceContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIGovernance.PackMethodPanic(
			definition.CreateProposalMethodName,
			title,
			description,
			url,
			votingPeriod,
		),
	}
}

func (ga *GovernanceApi) CastVote(id types.Hash, vote uint8) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.GovernanceContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIGovernance.PackMethodPanic(
			definition.CastVoteMethodName,
			id,
			vote,
		),
	}
}

func (ga *GovernanceApi) Execute(id types.Hash) *nom.AccountBlock {
	return &nom.AccountBlock{
		BlockType:     nom.BlockTypeUserSend,
		ToAddress:     types.GovernanceContract,
		TokenStandard: types.ZnnTokenStandard,
		Amount:        common.Big0,
		Data: definition.ABIGovernance.PackMethodPanic(
			definition.ExecuteMethodName,
			id,
		),
	}
}
