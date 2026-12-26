package i18n

type K struct{ key, text string }

func Key(key, text string, meta ...byte) *K { return &K{key, text} }

func Static(s string) *K { return &K{text: s} }

type Locale struct{ Code, NativeName string }
