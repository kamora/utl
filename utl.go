package utl

type KeyValuePair[T1 any, T2 any] struct {
	Key   T1
	Value T2
}

func Pair[T1 any, T2 any](key T1, value T2) *KeyValuePair[T1, T2] {
	return &KeyValuePair[T1, T2]{key, value}
}
