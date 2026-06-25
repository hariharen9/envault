package vault

import "os"

// lookupEnv wraps os.Getenv for testability.
func lookupEnv(key string) string {
	return os.Getenv(key)
}

// lookupHostname wraps os.Hostname for testability.
func lookupHostname() string {
	h, _ := os.Hostname()
	return h
}
