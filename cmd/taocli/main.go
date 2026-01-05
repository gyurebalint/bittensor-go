package main

import (
	"fmt"
	"github.com/gyurebalint/bittensor-go/pkg/chain"
	"log"
)

const FinneyEndpoint = "wss://entrypoint-finney.opentensor.ai:443"

func main() {
	client, err := chain.NewClient(FinneyEndpoint)
	if err != nil {
		log.Fatalf("❌ Initialization failed: %v", err)
	}

	height, err := client.GetBlockHeight()
	if err != nil {
		log.Fatalf("❌ Failed to read chain state: %v", err)
	}

	fmt.Printf("✅ Library check passed. Current Height: %d\n", height)
}
