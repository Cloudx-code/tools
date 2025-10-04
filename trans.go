package tools

func Bool2TinyInt(b bool) int8 {
	if b {
		return 1
	}
	return 0
}
