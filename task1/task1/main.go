package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/be013966a7804711a82a000f61f75a83")
	if err != nil {
		log.Fatal(err)
	}

	blockNumber := big.NewInt(5000000)
	// blockNumber := big.NewInt(9160690)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Block Number:", block.Number().Uint64())
	fmt.Println("Block Hash:", block.Hash().Hex())
	fmt.Println("Block Time:", block.Time())
	fmt.Println("Number of Transactions in Block:", len(block.Transactions()))
	fmt.Println("Miner Address:", block.Coinbase().Hex())
	fmt.Println("Parent Hash:", block.ParentHash().Hex())
	fmt.Println("Gas Used:", block.GasUsed())
	fmt.Println("Gas Limit:", block.GasLimit())
	fmt.Println("Difficulty:", block.Difficulty().Uint64())

	// 创建交易
	privateKey, err := crypto.HexToECDSA("37b51b6c4760339aab734595cb9c2f98ed1d4e97fc647e83000172dff26a3a79")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fmt.Println(publicKey)
	fmt.Println(publicKeyECDSA)
	fmt.Println(crypto.PubkeyToAddress(*publicKeyECDSA).Hex())
	nonce, err := client.PendingNonceAt(context.Background(), crypto.PubkeyToAddress(*publicKeyECDSA))
	value := big.NewInt(1e17) // 0.1 ether
	gasLimit := uint64(21000)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	toAddress := common.HexToAddress("0xDC0ceBEEcbF134F54D4B6f78d56b65B39F038083")
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)
	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("tx sent: %s", signedTx.Hash().Hex())
}
