package chain

import (
	"fmt"
	gsrpc "github.com/centrifuge/go-substrate-rpc-client/v4"
)

type Client struct {
	api *gsrpc.SubstrateAPI
}

func NewClient(url string) (*Client, error) {
	api, err := gsrpc.NewSubstrateAPI(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to substrate node: %w", err)
	}

	return &Client{api: api}, nil
}

func (c *Client) GetBlockHeight() (uint64, error) {
	hash, err := c.api.RPC.Chain.GetFinalizedHead()
	if err != nil {
		return 0, fmt.Errorf("failed to get finalized head: %w", err)
	}

	header, err := c.api.RPC.Chain.GetHeader(hash)
	if err != nil {
		return 0, fmt.Errorf("failed to get header: %w", err)
	}

	return uint64(header.Number), nil
}
