package main

func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isSymbol(c byte) bool {
	return c == '=' || c == '+' || c == '-' || c == '*' || c == '/' ||
		c == '(' || c == ')' || c == ';'
}

func Split(src string) []string {
	result := []string{}
	cur := []byte{}

	flush := func() {
		if len(cur) > 0 {
			result = append(result, string(cur))
			cur = cur[:0]
		}
	}

	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case isWhitespace(c):
			flush()
		case isSymbol(c):
			flush()
			result = append(result, string(c))
		default:
			cur = append(cur, c)
		}
	}
	flush()
	return result
}
