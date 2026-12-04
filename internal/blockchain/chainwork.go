package blockchain

import "math/big"

func calculateBlockChainWork(target Target) *big.Int {
	targetValue := new(big.Int).SetBytes(target[:])

	// work = 2^256 / (target + 1)
	numerator := new(big.Int).Lsh(big.NewInt(1), 256)
	denominator := new(big.Int).Add(targetValue, big.NewInt(1))

	work := new(big.Int).Div(numerator, denominator)

	return work
}

func calculateCumulativeChainWork(parentWork *big.Int, target Target) *big.Int {
	blockWork := calculateBlockChainWork(target)

	cumulativeWork := new(big.Int).Add(parentWork, blockWork)

	return cumulativeWork
}