package tokens

type TokenType uint8

type Token struct {
	Type TokenType
	Literal string
	Line int
	Column int
}

const (
	INVALID TokenType = iota
	EOF

	// Identifiers and values
	NAME
	TEXT
	NUMBER
	FLAG

	// Delimiters
	INPUT_HEADER
	STATE_HEADER
	HEADER_END
	ACTION
	ENCLOSING_ACTION
	ACTION_END

	// Operators
	COLON
	PLUS
	MINUS
	MULTIPLY
	DIVIDE
	REMAINDER
	GT
	LT
	GTE
	LTE
	PAREN
	PAREN_END

	// Keywords
	IS
	HAS
	IN
	OF
	WITH
	AND
	OR
	NOT
	IT
)

func (tt TokenType) String() string {
	switch tt {
	case INVALID: return "INVALID"
	case EOF: return "EOF"

	// Identifiers and values
	case NAME: return "NAME"
	case TEXT: return "TEXT"
	case NUMBER: return "NUMBER"
	case FLAG: return "FLAG"

	// Delimiters
	case INPUT_HEADER: return "INPUT_HEADER"
	case STATE_HEADER: return "STATE_HEADER"
	case HEADER_END: return "HEADER_END"
	case ACTION: return "ACTION"
	case ENCLOSING_ACTION: return "ENCLOSING_ACTION"
	case ACTION_END: return "ACTION_END"

	// Operators
	case COLON: return "COLON"
	case PLUS: return "PLUS"
	case MINUS: return "MINUS"
	case MULTIPLY: return "MULTIPLY"
	case DIVIDE: return "DIVIDE"
	case REMAINDER: return "REMAINDER"
	case GT: return "GT"
	case LT: return "LT"
	case GTE: return "GTE"
	case LTE: return "LTE"
	case PAREN: return "PAREN"
	case PAREN_END: return "PAREN_END"

	// Keywords
	case IS: return "IS"
	case HAS: return "HAS"
	case IN: return "IN"
	case OF: return "OF"
	case WITH: return "WITH"
	case AND: return "AND"
	case OR: return "OR"
	case NOT: return "NOT"
	case IT: return "IT"

	default: return "UNKNOWN"
	}
}
