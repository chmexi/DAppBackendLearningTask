package main

import (
	"context"
	"fmt"
	"os"

	"github.com/davecgh/go-spew/spew"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/gagliardetto/solana-go/text"
)

func readBlockInfo() {
	client := rpc.New(rpc.TestNet_RPC)
	processedBlockHeight, _ := client.GetBlockHeight(context.Background(), rpc.CommitmentProcessed)
	confirmedBlockHeight, _ := client.GetBlockHeight(context.Background(), rpc.CommitmentConfirmed)
	finalizedBlockHeight, _ := client.GetBlockHeight(context.Background(), rpc.CommitmentFinalized)
	finalizedBlockHash, _ := client.GetLatestBlockhash(context.TODO(), rpc.CommitmentFinalized)
	fmt.Printf("processedBlockHeight: %d\n", processedBlockHeight)
	fmt.Printf("confirmedBlockHeight: %d\n", confirmedBlockHeight)
	fmt.Printf("finalizedBlockHeight: %d\n", finalizedBlockHeight)
	// recentBlock, err := client.GetBlock(context.TODO(), uint64(finalizedBlockHash.Context.Slot))
	out, err := client.GetBlock(context.TODO(), uint64(finalizedBlockHash.Context.Slot))

	if err != nil {
		panic(err)
	}
	spew.Dump(out)

	{
		includeRewards := false
		out, err := client.GetBlockWithOpts(
			context.TODO(),
			uint64(finalizedBlockHash.Context.Slot),
			// You can specify more options here:
			&rpc.GetBlockOpts{
				Encoding:   solana.EncodingBase64,
				Commitment: rpc.CommitmentFinalized,
				// Get only signatures:
				TransactionDetails: rpc.TransactionDetailsSignatures,
				// Exclude rewards:
				Rewards: &includeRewards,
			},
		)
		if err != nil {
			panic(err)
		}
		spew.Dump(out)
	}
}

func webEventSubscribe() {
	ctx := context.Background()
	client, err := ws.Connect(context.Background(), rpc.DevNet_WS)
	if err != nil {
		panic(err)
	}
	privateKey, err := solana.PrivateKeyFromSolanaKeygenFile("/home/chmexi/.config/solana/id.json")
	if err != nil {
		panic(err)
	}
	{
		sub, err := client.AccountSubscribe(
			privateKey.PublicKey(),
			"",
		)
		if err != nil {
			panic(err)
		}
		defer sub.Unsubscribe()

		for {
			got, err := sub.Recv(ctx)
			if err != nil {
				panic(err)
			}
			spew.Dump(got)
		}
	}
}

func sendTransaction() {
	client := rpc.New(rpc.DevNet_RPC)

	// 替换为你的私钥（DevNet 测试用）
	privateKey, err := solana.PrivateKeyFromSolanaKeygenFile("/home/chmexi/.config/solana/id.json")
	if err != nil {
		panic(err)
	}
	from := privateKey.PublicKey()
	to := privateKey.PublicKey()
	recentHashOut, err := client.GetLatestBlockhash(context.Background(), rpc.CommitmentFinalized)
	recentHash := recentHashOut.Value.Blockhash
	if err != nil {
		panic(err)
	}

	tx, err := solana.NewTransaction(
		[]solana.Instruction{
			system.NewTransferInstruction(
				100_000_000,
				from,
				to,
			).Build(),
		},
		recentHash,
		solana.TransactionPayer(from),
	)
	if err != nil {
		panic(err)
	}

	_, err = tx.Sign(
		func(key solana.PublicKey) *solana.PrivateKey {
			if privateKey.PublicKey().Equals(key) {
				return &privateKey
			}
			return nil
		},
	)

	if err != nil {
		panic(fmt.Errorf("unable to sign transaction: %w", err))
	}
	spew.Dump(tx)
	// Pretty print the transaction:
	tx.EncodeTree(text.NewTreeEncoder(os.Stdout, "Transfer SOL"))

	// wsClient, err := ws.Connect(context.Background(), rpc.DevNet_WS)
	// if err != nil {
	// 	panic(err)
	// }
	// sig, err := confirm.SendAndConfirmTransaction(
	// 	context.TODO(),
	// 	client,
	// 	wsClient,
	// 	tx,
	// )
	sig, err := client.SendTransaction(context.Background(), tx)
	if err != nil {
		panic(err)
	}
	spew.Dump(sig)
}

func main() {
	readBlockInfo()
	sendTransaction()
	webEventSubscribe()
}
