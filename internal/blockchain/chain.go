package blockchain

import (
	"errors"
	"fmt"
	"math/big"
	"time"
)

const (
	MaxFutureSeconds = 120
)

type Chain struct {
	blockIndex map[Hash]*BlockNode
	genesis    *BlockNode
	bestTip    *BlockNode
}

func NewChain() (*Chain, error) {
	genesisNode := newGenesisNode()

	return &Chain{
		blockIndex: map[Hash]*BlockNode{genesisNode.Block.Hash(): genesisNode},
		genesis:    genesisNode,
		bestTip:    genesisNode,
	}, nil
}

// Blocks returns the active chain in order from genesis to the best tip.
func (c *Chain) Blocks() []Block {
	blocks := make([]Block, c.Len())
	if len(blocks) > 0 {
		for node := c.bestTip; node != nil; node = node.Parent {
			blocks[node.Height] = node.Block
		}
	}
	return blocks
}

func (c *Chain) MineBlockOnBestTip(data string, timestamp int64) (Block, error) {
	if c == nil || c.bestTip == nil {
		return Block{}, errors.New("chain is empty")
	}

	parentHash := c.bestTip.Block.Hash()

	return c.MineNextBlock(parentHash, data, timestamp)
}

func (c *Chain) MineNextBlock(parentHash Hash, data string, timestamp int64) (Block, error) {
	if c == nil || len(c.blockIndex) == 0 {
		return Block{}, errors.New("chain is empty")
	}

	parent, exists := c.blockIndex[parentHash]
	if !exists {
		return Block{}, fmt.Errorf("parent block with hash %x not found", parentHash)
	}

	if err := validateTimestamp(
		parent.Block.Header.Timestamp,
		timestamp,
	); err != nil {
		return Block{}, err
	}

	if err := validateFutureTimestamp(
		timestamp,
		time.Now().Unix(),
	); err != nil {
		return Block{}, err
	}

	block, err := mineBlock(
		data,
		parent.Block.Hash(),
		requiredTarget(parent),
		timestamp,
	)

	if err != nil {
		return Block{}, fmt.Errorf("failed to mine block: %v", err)
	}

	return block, nil
}

func (c *Chain) AddBlock(block Block) error {
	if c == nil || c.bestTip == nil || len(c.blockIndex) == 0 {
		return errors.New("chain is empty")
	}

	hash := block.Hash()

	if _, exists := c.blockIndex[hash]; exists {
		return fmt.Errorf("block with hash %x already exists in the chain", hash)
	}

	parent, exists := c.blockIndex[block.Header.PreviousHash]
	if !exists || parent == nil {
		return fmt.Errorf("parent block with hash %x not found", block.Header.PreviousHash)
	}

	if err := validateConsensus(block, parent); err != nil {
		return err
	}

	node, err := newBlockNode(block, parent)

	if err != nil {
		return fmt.Errorf("failed to create block node: %v", err)
	}

	c.blockIndex[hash] = node

	if node.ChainWork.Cmp(c.bestTip.ChainWork) > 0 {
		c.bestTip = node
	}

	return nil
}

func (c *Chain) Len() int {
	if c == nil || c.bestTip == nil {
		return 0
	}
	return int(c.bestTip.Height) + 1
}

func (c *Chain) Validate() error {
	if c == nil || c.bestTip == nil || len(c.blockIndex) == 0 {
		return errors.New("chain is empty")
	}

	if c.genesis == nil || c.blockIndex[genesisHash] != c.genesis {
		return errors.New("missing genesis block")
	}

	if c.genesis.Block != genesisBlock() ||
		c.genesis.Block.Hash() != genesisHash ||
		c.genesis.Parent != nil ||
		c.genesis.Height != 0 {
		return errors.New("invalid genesis block")
	}

	genesisWork := calculateBlockChainWork(c.genesis.Block.Header.Target)

	if c.genesis.ChainWork == nil ||
		c.genesis.ChainWork.Cmp(genesisWork) != 0 {
		return errors.New("invalid genesis block work")
	}

	// Check all links and heights before consensus checks walk ancestors.

	for hash, node := range c.blockIndex {
		if node == nil {
			return errors.New("nil block node in index")
		}

		if node.Block.Hash() != hash {
			return fmt.Errorf("block node hash mismatch: expected %x, got %x", hash, node.Block.Hash())
		}

		if hash == genesisHash {
			continue
		}

		if node.Parent == nil || c.blockIndex[node.Block.Header.PreviousHash] != node.Parent {
			return fmt.Errorf("block %x has an invalid parent", hash)
		}
		if node.Height == 0 || node.Height-1 != node.Parent.Height {
			return fmt.Errorf("block %x has an invalid height", hash)
		}
	}

	expectedBest := c.genesis
	for _, node := range c.blockIndex {
		if node == c.genesis {
			continue
		}
		if err := validateConsensus(node.Block, node.Parent); err != nil {
			return fmt.Errorf("block #%d: %w", node.Height, err)
		}
		if node.Parent.ChainWork == nil || node.ChainWork == nil {
			return fmt.Errorf("block node with hash %x has nil chain work", node.Block.Hash())
		}

		work := calculateBlockChainWork(node.Block.Header.Target)

		expectedCumulativeWork := new(big.Int).Add(node.Parent.ChainWork, work)

		if node.ChainWork.Cmp(expectedCumulativeWork) != 0 {
			return fmt.Errorf("block node with hash %x has incorrect cumulative work", node.Block.Hash())
		}

		if node.ChainWork.Cmp(expectedBest.ChainWork) > 0 {
			expectedBest = node
		}
	}

	indexedTip, exists := c.blockIndex[c.bestTip.Block.Hash()]

	if !exists || indexedTip != c.bestTip {
		return errors.New("best tip is not in the block index")
	}

	if c.bestTip.ChainWork == nil ||
		c.bestTip.ChainWork.Cmp(expectedBest.ChainWork) != 0 {
		return errors.New("best tip has incorrect cumulative work")
	}

	return nil
}

func (c *Chain) RequiredTarget() Target {
	if c == nil || c.bestTip == nil {
		return InitialTarget()
	}
	return requiredTarget(c.bestTip)
}

func requiredTarget(parent *BlockNode) Target {
	nextHeight := parent.Height + 1

	if nextHeight <= uint64(RetargetInterval) {
		return InitialTarget()
	}

	if ((nextHeight - 1) % uint64(RetargetInterval)) != 0 {
		return parent.Block.Header.Target
	}

	first := parent

	for range RetargetInterval {
		first = first.Parent
	}

	actualTimestamp := parent.Block.Header.Timestamp - first.Block.Header.Timestamp

	return calculateNextTarget(parent.Block.Header.Target, actualTimestamp)
}

func validateConsensus(block Block, parent *BlockNode) error {
	if parent == nil {
		return errors.New("parent block is nil")
	}

	if block.Header.Version != blockVersion {
		return errors.New("unsupported block version")
	}

	if block.Header.PreviousHash != parent.Block.Hash() {
		return errors.New("invalid previous hash")
	}

	if block.Header.DataHash != hashBytes([]byte(block.Data)) {
		return errors.New("invalid data hash")
	}

	if err := validateTimestamp(
		parent.Block.Header.Timestamp,
		block.Header.Timestamp,
	); err != nil {
		return err
	}

	if err := validateFutureTimestamp(
		block.Header.Timestamp,
		time.Now().Unix(),
	); err != nil {
		return err
	}

	requiredTarget := requiredTarget(parent)

	if block.Header.Target != requiredTarget {
		return errors.New("invalid target")
	}

	if !meetsTarget(block.Hash(), block.Header.Target) {
		return errors.New("invalid proof of work")
	}

	return nil
}

func validateTimestamp(previous, timestamp int64) error {
	if timestamp <= previous {
		return errors.New(
			"timestamp must be greater than previous block's timestamp",
		)
	}

	return nil
}

func validateFutureTimestamp(timestamp, now int64) error {
	if timestamp > now+MaxFutureSeconds {
		return errors.New("timestamp is too far in the future")
	}

	return nil
}
