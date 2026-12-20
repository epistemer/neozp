package errors

type K struct{ key string }

func (k *K) Error() string { return k.key }

func Key(key, text string) *K { return &K{key} }
