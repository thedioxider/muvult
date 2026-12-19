package database

import (
	"errors"
	"fmt"
)

var ErrFactoryMissing = errors.New("no database factory registered")
var ErrAlreadyOpen = errors.New("database is already open")
var ErrNotOpen = errors.New("database is not open")

func NewErrFactoryMissing(kind Kind) error {
	return fmt.Errorf("%w for %s", ErrFactoryMissing, kind)
}
