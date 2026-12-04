package blockchain

import (
	"errors"
	"math/big"
)

type BlockNode struct {
	Block     Block
	Parent    *BlockNode
	Height    uint64
	ChainWork *big.Int
}

func newGenesisNode() *BlockNode {
	genesis := genesisBlock()

	work := calculateBlockChainWork(genesis.Header.Target)

	return &BlockNode{
		Block:     genesis,
		Parent:    nil,
		Height:    0,
		ChainWork: work,
	}
}

func newBlockNode(block Block, parent *BlockNode) (*BlockNode, error) {
	if parent == nil {
		return nil, errors.New("parent block node is nil")
	}

	work := calculateBlockChainWork(block.Header.Target)

	cumulativeWork := new(big.Int).Add(parent.ChainWork, work)

	return &BlockNode{
		Block:     block,
		Parent:    parent,
		Height:    parent.Height + 1,
		ChainWork: cumulativeWork,
	}, nil
}
