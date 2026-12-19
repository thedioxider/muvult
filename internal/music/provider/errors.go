package provider

import "errors"

var ErrUnknownProvider = errors.New("unknown provider")
var ErrCredentialsFactoryMissing = errors.New("no credentials factory registered")
