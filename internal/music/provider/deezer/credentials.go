package deezer

import (
	"encoding/json/v2"
	"errors"

	"dev.diomentia.space/muvult/internal/music/provider"
)

type Credentials struct {
	arl string
}

type credentialsDTO struct {
	ARL string `json:"arl"`
}

func (c *Credentials) UnmarshalJSON(raw []byte) error {
	var dto credentialsDTO
	err := json.Unmarshal(raw, &dto)
	if err != nil {
		return err
	}

	creds := Credentials{
		arl: dto.ARL,
	}
	if err = creds.validate(); err != nil {
		return err
	}

	*c = creds
	return nil
}

func (c Credentials) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}

	return json.Marshal(credentialsDTO{
		ARL: c.arl,
	})
}

func (c Credentials) validate() error {
	if c.arl == "" {
		return errors.New("ARL is required in Deezer credentials")
	}

	return nil
}

func (c Credentials) Provider() provider.Name {
	return provider.Deezer
}

func (c Credentials) NewClient() (provider.Client, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}

	return &Client{
		credentials: c,
	}, nil
}

func init() {
	provider.CredentialsRegistry[provider.Deezer] = func() provider.Credentials {
		return &Credentials{}
	}
}
