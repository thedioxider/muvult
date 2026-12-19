package subscriptions

import (
	"encoding"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Name struct {
	value string
}

const NameMaxLength = 64

func NewName(s string) (Name, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return Name{}, nil
	case !utf8.ValidString(s):
		return Name{}, fmt.Errorf("%w: invalid UTF-8", ErrInvalidName)
	case utf8.RuneCountInString(s) > NameMaxLength:
		return Name{}, fmt.Errorf("%w: exceeds %d characters", ErrInvalidName, NameMaxLength)
	}
	for _, char := range s {
		if !unicode.IsPrint(char) {
			return Name{}, fmt.Errorf("%w: unsupported characters", ErrInvalidName)
		}
	}
	return Name{s}, nil
}

func (n Name) String() string {
	return n.value
}

var _ fmt.Stringer = Name{}

func (n Name) MarshalText() ([]byte, error) {
	return []byte(n.value), nil
}

var _ encoding.TextMarshaler = Name{}

func (n *Name) UnmarshalText(text []byte) error {
	name, err := NewName(string(text))
	if err != nil {
		return err
	}
	*n = name
	return nil
}

var _ encoding.TextUnmarshaler = (*Name)(nil)
