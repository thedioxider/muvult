package provider

import (
	"encoding"
	"fmt"
)

type Name string

const (
	Deezer Name = "deezer"
)

func ParseName(s string) (Name, error) {
	switch name := Name(s); name {
	case Deezer:
		return name, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownProvider, s)
	}
}

func (n *Name) UnmarshalText(text []byte) error {
	name, err := ParseName(string(text))
	if err != nil {
		return err
	}
	*n = name
	return nil
}

var _ encoding.TextUnmarshaler = (*Name)(nil)
