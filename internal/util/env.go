package util

import "os"

func EnvString(key, fallback string) string {
	value, isPresent := os.LookupEnv(key)
	if isPresent {
		return value
	}
	return fallback
}
