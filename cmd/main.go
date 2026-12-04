package main

import (
	"fmt"
	"log"
	"time"

	"github.com/zakhar010/pow-blockchain/internal/blockchain"
)

func main() {
	chain, err := blockchain.NewChain()
	if err != nil {
		log.Fatalln("error creating blockchain")
	}

	timestamp := time.Now().Add(-time.Hour).Unix()

	fmt.Println("creating blockchain")

	timestamp++

	a1, err := mineAndAddOnBestTip(chain, "a1", timestamp)
	if err != nil {
		log.Fatalln(err)
	}

	timestamp++

	a2, err := mineAndAddOnBestTip(chain, "a2", timestamp)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("blockchain tree:")
	fmt.Println("genesis -> a1 -> a2 ")
	fmt.Println("extending branch A")

	timestamp++

	_, err = mineAndAddOnBestTip(chain, "a3", timestamp)
	if err != nil {
		log.Fatalln(err)
	}

	timestamp++

	a4, err := mineAndAddOnBestTip(chain, "a4", timestamp)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("blockchain tree after extending branch A:")
	fmt.Println("genesis -> a1 -> a2 -> a3 -> a4")

	fmt.Println("creating separate branch B from a2")

	timestamp++

	b1, err := mineAndAddOnParent(
		chain,
		a2.Hash(),
		"b1",
		timestamp,
	)
	if err != nil {
		log.Fatalln(err)
	}

	timestamp++

	b2, err := mineAndAddOnParent(
		chain,
		b1.Hash(),
		"b2",
		timestamp,
	)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("blockchain tree after creating new branch")
	fmt.Println("genesis -> a1 -> a2")
	fmt.Println("                  |--- a3 -> a4 <-- active branch")
	fmt.Println("                  |--- b1 -> b2 <-- side branch")
	fmt.Printf("active chain length: %d\n", chain.Len())

	fmt.Println("extending branch B")

	timestamp++

	b3, err := mineAndAddOnParent(
		chain,
		b2.Hash(),
		"B3",
		timestamp,
	)

	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("blockchain tree after extending branch B:")
	fmt.Println("genesis -> a1 -> a2")
	fmt.Println("                  |--- a3 -> a4 <-- side branch")
	fmt.Println("                  |--- b1 -> b2 -> b3 <-- active branch")
	fmt.Printf("active chain length: %d\n", chain.Len())

	timestamp++

	nextBlock, err := chain.MineBlockOnBestTip(
		"block after reorganization",
		timestamp,
	)
	if err != nil {
		log.Fatalln(err)
	}

	if nextBlock.Header.PreviousHash != b3.Hash() {
		log.Fatalln("next block does not extend the best tip")
	}

	fmt.Println("blockchain validation after reorganization")

	if err := chain.Validate(); err != nil {
		log.Fatalf("blockchain validation failed: %v", err)
	}

	fmt.Println("blockchain is valid")

	_ = a1
	_ = a4
}

func mineAndAddOnBestTip(
	chain *blockchain.Chain,
	data string,
	timestamp int64,
) (blockchain.Block, error) {
	block, err := chain.MineBlockOnBestTip(data, timestamp)
	if err != nil {
		return blockchain.Block{}, fmt.Errorf("mine %s: %w", data, err)
	}

	if err := chain.AddBlock(block); err != nil {
		return blockchain.Block{}, fmt.Errorf("add %s: %w", data, err)
	}

	fmt.Printf("mined %s: %x\n", data, block.Hash())

	return block, nil
}

func mineAndAddOnParent(
	chain *blockchain.Chain,
	parentHash blockchain.Hash,
	data string,
	timestamp int64,
) (blockchain.Block, error) {
	block, err := chain.MineNextBlock(parentHash, data, timestamp)
	if err != nil {
		return blockchain.Block{}, fmt.Errorf("mine %s: %w", data, err)
	}

	if err := chain.AddBlock(block); err != nil {
		return blockchain.Block{}, fmt.Errorf("add %s: %w", data, err)
	}

	fmt.Printf("mined %s: %x\n", data, block.Hash())

	return block, nil
}
