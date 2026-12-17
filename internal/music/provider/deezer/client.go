package deezer

import (
	"errors"

	"dev.diomentia.space/muvult/internal/music/provider"
)

type Credentials struct {
	ARL string `json:"arl"`
}

func (c Credentials) Validate() error {
	if c.ARL == "" {
		return errors.New("ARL is required in Deezer credentials")
	}

	return nil
}

type Client struct {
	credentials Credentials
}

func NewClient(c Credentials) (*Client, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}

	return &Client{
		credentials: c,
	}, nil
}

func (c *Client) Credentials() any {
	return &c.credentials
}

var _ provider.Client = (*Client)(nil)
