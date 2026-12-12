package main

type Token string

const (
	TokenVar     Token = "VAR"
	TokenIntLit  Token = "INT_LIT"
	TokenAssign  Token = "ASSIGN"
	TokenArithOp Token = "ARITH_OP"
	TokenLParen  Token = "LPAREN"
	TokenRParen  Token = "RPAREN"
	TokenSemi    Token = "SEMI"
	TokenReject  Token = "REJECTED"
)

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func dfaVariable(s string) Token {
	if len(s) == 0 {
		return TokenReject
	}

	state := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch state {
		case 0:
			if isLetter(ch) || ch == '_' {
				state = 1
			} else {
				return TokenReject
			}
		case 1:
			if isLetter(ch) || isDigit(ch) || ch == '_' {
				state = 1
			} else {
				return TokenReject
			}
		}
	}

	if state == 1 {
		return TokenVar
	}
	return TokenReject
}

func dfaInteger(s string) Token {
	if len(s) == 0 {
		return TokenReject
	}

	state := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch state {
		case 0:
			if isDigit(ch) {
				state = 1
			} else {
				return TokenReject
			}
		case 1:
			if isDigit(ch) {
				state = 1
			} else {
				return TokenReject
			}
		}
	}

	if state == 1 {
		return TokenIntLit
	}
	return TokenReject
}

func dfaAssignOp(s string) Token {
	state := 0
	for i := 0; i < len(s); i++ {
		if state == 0 && s[i] == '=' {
			state = 1
		} else {
			return TokenReject
		}
	}
	if state == 1 {
		return TokenAssign
	}
	return TokenReject
}

func dfaArithOp(s string) Token {
	state := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if state == 0 && (ch == '+' || ch == '-' || ch == '*' || ch == '/') {
			state = 1
		} else {
			return TokenReject
		}
	}
	if state == 1 {
		return TokenArithOp
	}
	return TokenReject
}

func dfaDelimiter(s string) Token {
	if len(s) != 1 {
		return TokenReject
	}

	switch s[0] {
	case '(':
		return TokenLParen
	case ')':
		return TokenRParen
	case ';':
		return TokenSemi
	default:
		return TokenReject
	}
}

func MultiDFA(lexemes []string) ([]Token, bool) {
	var result []Token

	dfaList := []func(string) Token{
		dfaVariable,
		dfaInteger,
		dfaAssignOp,
		dfaArithOp,
		dfaDelimiter,
	}

	for _, lex := range lexemes {
		matchedToken := TokenReject

		for _, dfaFunc := range dfaList {
			tok := dfaFunc(lex)
			if tok != TokenReject {
				matchedToken = tok
				break
			}
		}

		if matchedToken == TokenReject {
			return nil, false
		}

		result = append(result, matchedToken)
	}

	return result, true
}