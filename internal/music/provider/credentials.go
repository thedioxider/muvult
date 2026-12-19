package provider

import (
	"encoding/json/v2"
	"fmt"
)

type Credentials interface {
	Provider() Name
	NewClient() (Client, error)
	json.Marshaler
	json.Unmarshaler
}

type CredentialsFactory func() Credentials

var CredentialsRegistry = make(map[Name]CredentialsFactory)

func UnmarshalCredentials(name Name, raw []byte) (Credentials, error) {
	factory, ok := CredentialsRegistry[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrCredentialsFactoryMissing, name)
	}

	creds := factory()

	if err := creds.UnmarshalJSON(raw); err != nil {
		return nil, err
	}

	return creds, nil
}
