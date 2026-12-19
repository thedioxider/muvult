package provider

import (
	"errors"
	"fmt"
)

var ErrUnknownProvider = errors.New("unknown provider")
var ErrCredentialsFactoryMissing = errors.New("no credentials factory registered")

func NewErrCredentialsFactoryMissing(name Name) error {
	return fmt.Errorf("%w for %s", ErrCredentialsFactoryMissing, name)
}
