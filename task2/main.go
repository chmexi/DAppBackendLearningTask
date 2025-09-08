package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"task2/NB"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/be013966a7804711a82a000f61f75a83")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("37b51b6c4760339aab734595cb9c2f98ed1d4e97fc647e83000172dff26a3a79")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice
	/*
		address, tx, instance, err := NB.DeployNB(auth, client)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(address.Hex())
		fmt.Println(tx.Hash().Hex())
		_ = instance
	*/
	fromAddress = common.HexToAddress("0xDC0ceBEEcbF134F54D4B6f78d56b65B39F038083")
	nbAddress := "0xE60058284CC6f54045c5B3770a156033c32D2884"
	nbContract, err := NB.NewNB(common.HexToAddress(nbAddress), client)
	if err != nil {
		log.Fatal(err)
	}

	isNb, err := nbContract.IsNB(&bind.CallOpts{}, fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(fromAddress.Hex(), isNb)

	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	tx, err := nbContract.SetNB(opt, fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:", tx.Hash().Hex())
	fmt.Println("我说他nb之后")
	isNb, err = nbContract.IsNB(&bind.CallOpts{}, fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(fromAddress.Hex(), isNb)
}
