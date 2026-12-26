package mapkeys

type Color string

const Red Color = "red"

const keyAbout = "about"

func payloads(m map[string]string) {
	_ = m["about"]                      // want `map key "about" is written by hand; use a struct, or a key type with declared constants`
	_ = map[string]string{"until": "x"} // want `map key "until" is written by hand; use a struct, or a key type with declared constants`
	_ = m[keyAbout]
	_ = map[Color]int{Red: 1}
	_ = map[string]int{"": 0}
	s := []string{"a"}
	_ = s
}
