package utility

import "errors"

func KeyExistsInMap[K comparable, V any](m map[K]V, key K) bool {
	_, ok := m[key]
	return ok
}

var ErrMissingRequiredEnvironment = errors.New("missing Environment in remote config")
