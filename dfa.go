package main


func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func RunDFACharVariable(state int, ch byte) int {
	switch state {
	case 0:
		if isLetter(ch) || ch == '_' {
			return 1
		}
		return 2
	case 1:
		if isLetter(ch) || isDigit(ch) || ch == '_' {
			return 1
		}
		return 2
	default:
		return 2
	}
}

func dfaVariable(s string) (Token, bool) {
	if len(s) == 0 {
		return "", false
	}
	state := 0
	for i := 0; i < len(s); i++ {
		state = RunDFACharVariable(state, s[i])
	}
	if state == 1 {
		return VAR, true
	}
	return "", false
}

func RunDFACharInteger(state int, ch byte) int {
	switch state {
	case 0, 1:
		if isDigit(ch) {
			return 1
		}
		return 2
	default:
		return 2
	}
}

func dfaInteger(s string) (Token, bool) {
	if len(s) == 0 {
		return "", false
	}
	state := 0
	for i := 0; i < len(s); i++ {
		state = RunDFACharInteger(state, s[i])
	}
	if state == 1 {
		return INT_LIT, true
	}
	return "", false
}

func RunDFACharAssignOp(state int, ch byte) int {
	if state == 0 && ch == '=' {
		return 1
	}
	return 2
}

func dfaAssignOp(s string) (Token, bool) {
	if len(s) == 0 {
		return "", false
	}
	state := 0
	for i := 0; i < len(s); i++ {
		state = RunDFACharAssignOp(state, s[i])
	}
	if state == 1 {
		return ASSIGN, true
	}
	return "", false
}

func RunDFACharArithOp(state int, ch byte) int {
	if state == 0 && (ch == '+' || ch == '-' || ch == '*' || ch == '/') {
		return 1
	}
	return 2
}

func dfaArithOp(s string) (Token, bool) {
	if len(s) == 0 {
		return "", false
	}
	state := 0
	for i := 0; i < len(s); i++ {
		state = RunDFACharArithOp(state, s[i])
	}
	if state == 1 {
		return ARITH_OP, true
	}
	return "", false
}

func RunDFACharDelimiter(state int, ch byte) int {
	if state == 0 {
		switch ch {
		case '(':
			return 1
		case ')':
			return 2
		case ';':
			return 3
		}
	}
	return 4
}

func dfaDelimiter(s string) (Token, bool) {
	if len(s) == 0 {
		return "", false
	}
	state := 0
	for i := 0; i < len(s); i++ {
		state = RunDFACharDelimiter(state, s[i])
	}
	switch state {
	case 1:
		return LPAREN, true
	case 2:
		return RPAREN, true
	case 3:
		return SEMI, true
	}
	return "", false
}


type dfaFunc func(string) (Token, bool)

var dfaList = []dfaFunc{
	dfaVariable,
	dfaInteger,
	dfaAssignOp,
	dfaArithOp,
	dfaDelimiter,
}

func ClassifyOne(s string) (Token, bool) {
	for _, f := range dfaList {
		if tok, ok := f(s); ok {
			return tok, true
		}
	}
	return "", false
}

func MultiDFA(strs []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(strs))
	for _, s := range strs {
		tok, ok := ClassifyOne(s)
		if !ok {
			return nil, false
		}
		tokens = append(tokens, tok)
	}
	return tokens, true
}
