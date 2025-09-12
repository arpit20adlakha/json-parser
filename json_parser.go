package main

type TokenType int

const (
	TokenEOF TokenType = iota
	TokenLeftBrace
	TokenRightBrace
	TokenLeftBracket
	TokenRightBracket
	TokenComma
	TokenColon
	TokenString
	TokenNumber
	TokenTrue
	TokenFalse
	TokenNull
	TokenError
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int
}

type Lexer struct {
	input string
	pos   int
	char  byte
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.pos >= len(l.input) {
		l.char = 0
	} else {
		l.char = l.input[l.pos]
	}
	l.pos++
}

func (l *Lexer) peekChar() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) skipWhitespace() {
	for l.char == ' ' || l.char == '\t' || l.char == '\n' || l.char == '\r' {
		l.readChar()
	}
}

func (l *Lexer) readString() string {
	position := l.pos
	l.readChar()
	
	for l.char != '"' && l.char != 0 {
		if l.char == '\\' {
			l.readChar()
		}
		l.readChar()
	}
	
	result := l.input[position:l.pos-1]
	return result
}

func (l *Lexer) readNumber() string {
	position := l.pos - 1
	
	if l.char == '-' {
		l.readChar()
	}
	
	if l.char == '0' {
		l.readChar()
	} else {
		for isDigit(l.char) {
			l.readChar()
		}
	}
	
	if l.char == '.' {
		l.readChar()
		for isDigit(l.char) {
			l.readChar()
		}
	}
	
	if l.char == 'e' || l.char == 'E' {
		l.readChar()
		if l.char == '+' || l.char == '-' {
			l.readChar()
		}
		for isDigit(l.char) {
			l.readChar()
		}
	}
	
	return l.input[position : l.pos-1]
}

func (l *Lexer) readIdentifier() string {
	position := l.pos - 1
	for isLetter(l.char) {
		l.readChar()
	}
	return l.input[position : l.pos-1]
}

func (l *Lexer) NextToken() Token {
	var tok Token
	
	l.skipWhitespace()
	
	switch l.char {
	case '{':
		tok = Token{Type: TokenLeftBrace, Value: string(l.char), Pos: l.pos - 1}
	case '}':
		tok = Token{Type: TokenRightBrace, Value: string(l.char), Pos: l.pos - 1}
	case '[':
		tok = Token{Type: TokenLeftBracket, Value: string(l.char), Pos: l.pos - 1}
	case ']':
		tok = Token{Type: TokenRightBracket, Value: string(l.char), Pos: l.pos - 1}
	case ',':
		tok = Token{Type: TokenComma, Value: string(l.char), Pos: l.pos - 1}
	case ':':
		tok = Token{Type: TokenColon, Value: string(l.char), Pos: l.pos - 1}
	case '"':
		tok.Type = TokenString
		tok.Value = l.readString()
		tok.Pos = l.pos - len(tok.Value) - 1
	case 0:
		tok = Token{Type: TokenEOF, Value: "", Pos: l.pos}
	default:
		if isDigit(l.char) || l.char == '-' {
			tok.Type = TokenNumber
			tok.Value = l.readNumber()
			tok.Pos = l.pos - len(tok.Value)
			return tok
		} else if isLetter(l.char) {
			tok.Value = l.readIdentifier()
			tok.Pos = l.pos - len(tok.Value)
			switch tok.Value {
			case "true":
				tok.Type = TokenTrue
			case "false":
				tok.Type = TokenFalse
			case "null":
				tok.Type = TokenNull
			default:
				tok.Type = TokenError
			}
			return tok
		} else {
			tok = Token{Type: TokenError, Value: string(l.char), Pos: l.pos - 1}
		}
	}
	
	l.readChar()
	return tok
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

type JSONValue interface{}

type JSONObject map[string]JSONValue
type JSONArray []JSONValue

type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(input string) *Parser {
	p := &Parser{lexer: NewLexer(input)}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) parseValue() (JSONValue, error) {
	switch p.curToken.Type {
	case TokenString:
		return p.parseString()
	case TokenNumber:
		return p.parseNumber()
	case TokenTrue:
		p.nextToken()
		return true, nil
	case TokenFalse:
		p.nextToken()
		return false, nil
	case TokenNull:
		p.nextToken()
		return nil, nil
	case TokenLeftBrace:
		return p.parseObject()
	case TokenLeftBracket:
		return p.parseArray()
	default:
		return nil, &ParseError{"unexpected token", p.curToken.Pos}
	}
}

func (p *Parser) parseString() (string, error) {
	value := p.curToken.Value
	p.nextToken()
	return p.unescapeString(value)
}

func (p *Parser) parseNumber() (interface{}, error) {
	value := p.curToken.Value
	p.nextToken()
	
	hasDecimal := false
	hasExponent := false
	
	for i := 0; i < len(value); i++ {
		if value[i] == '.' {
			hasDecimal = true
		}
		if value[i] == 'e' || value[i] == 'E' {
			hasExponent = true
		}
	}
	
	if hasDecimal || hasExponent {
		return parseFloat(value)
	}
	return parseInt(value)
}

func (p *Parser) parseObject() (JSONObject, error) {
	obj := make(JSONObject)
	
	if p.peekToken.Type == TokenRightBrace {
		p.nextToken()
		p.nextToken()
		return obj, nil
	}
	
	p.nextToken()
	
	for {
		if p.curToken.Type != TokenString {
			return nil, &ParseError{"expected string key", p.curToken.Pos}
		}
		
		key, err := p.parseString()
		if err != nil {
			return nil, err
		}
		
		if p.curToken.Type != TokenColon {
			return nil, &ParseError{"expected colon", p.curToken.Pos}
		}
		p.nextToken()
		
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		
		obj[key] = value
		
		if p.curToken.Type == TokenRightBrace {
			break
		}
		
		if p.curToken.Type != TokenComma {
			return nil, &ParseError{"expected comma or right brace", p.curToken.Pos}
		}
		p.nextToken()
		
		if p.curToken.Type == TokenRightBrace {
			return nil, &ParseError{"trailing comma not allowed", p.curToken.Pos}
		}
	}
	
	p.nextToken()
	return obj, nil
}

func (p *Parser) parseArray() (JSONArray, error) {
	var arr JSONArray
	
	if p.peekToken.Type == TokenRightBracket {
		p.nextToken()
		p.nextToken()
		return arr, nil
	}
	
	p.nextToken()
	
	for {
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		
		arr = append(arr, value)
		
		if p.curToken.Type == TokenRightBracket {
			break
		}
		
		if p.curToken.Type != TokenComma {
			return nil, &ParseError{"expected comma or right bracket", p.curToken.Pos}
		}
		p.nextToken()
		
		if p.curToken.Type == TokenRightBracket {
			return nil, &ParseError{"trailing comma not allowed", p.curToken.Pos}
		}
	}
	
	p.nextToken()
	return arr, nil
}

func (p *Parser) Parse() (JSONValue, error) {
	return p.parseValue()
}

type ParseError struct {
	Message string
	Pos     int
}

func (e *ParseError) Error() string {
	return e.Message
}

func (p *Parser) unescapeString(s string) (string, error) {
	result := make([]byte, 0, len(s))
	
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '"':
				result = append(result, '"')
			case '\\':
				result = append(result, '\\')
			case '/':
				result = append(result, '/')
			case 'b':
				result = append(result, '\b')
			case 'f':
				result = append(result, '\f')
			case 'n':
				result = append(result, '\n')
			case 'r':
				result = append(result, '\r')
			case 't':
				result = append(result, '\t')
			case 'u':
				if i+5 < len(s) {
					hex := s[i+2 : i+6]
					codepoint, err := parseHex(hex)
					if err != nil {
						return "", err
					}
					
					if codepoint <= 0x7F {
						result = append(result, byte(codepoint))
					} else if codepoint <= 0x7FF {
						result = append(result, byte(0xC0|(codepoint>>6)))
						result = append(result, byte(0x80|(codepoint&0x3F)))
					} else {
						result = append(result, byte(0xE0|(codepoint>>12)))
						result = append(result, byte(0x80|((codepoint>>6)&0x3F)))
						result = append(result, byte(0x80|(codepoint&0x3F)))
					}
					i += 4
				} else {
					return "", &ParseError{"invalid unicode escape", i}
				}
			default:
				return "", &ParseError{"invalid escape sequence", i}
			}
			i++
		} else {
			result = append(result, s[i])
		}
	}
	
	return string(result), nil
}

func parseFloat(s string) (float64, error) {
	var result float64
	var sign float64 = 1
	i := 0
	
	if i < len(s) && s[i] == '-' {
		sign = -1
		i++
	}
	
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		result = result*10 + float64(s[i]-'0')
		i++
	}
	
	if i < len(s) && s[i] == '.' {
		i++
		decimal := 0.1
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			result += float64(s[i]-'0') * decimal
			decimal *= 0.1
			i++
		}
	}
	
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expSign := 1
		if i < len(s) && s[i] == '+' {
			i++
		} else if i < len(s) && s[i] == '-' {
			expSign = -1
			i++
		}
		
		exp := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			exp = exp*10 + int(s[i]-'0')
			i++
		}
		
		for j := 0; j < exp; j++ {
			if expSign == 1 {
				result *= 10
			} else {
				result /= 10
			}
		}
	}
	
	return sign * result, nil
}

func parseInt(s string) (int64, error) {
	var result int64
	var sign int64 = 1
	i := 0
	
	if i < len(s) && s[i] == '-' {
		sign = -1
		i++
	}
	
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		result = result*10 + int64(s[i]-'0')
		i++
	}
	
	return sign * result, nil
}

func parseHex(s string) (int, error) {
	result := 0
	for i := 0; i < len(s); i++ {
		result *= 16
		if s[i] >= '0' && s[i] <= '9' {
			result += int(s[i] - '0')
		} else if s[i] >= 'a' && s[i] <= 'f' {
			result += int(s[i] - 'a' + 10)
		} else if s[i] >= 'A' && s[i] <= 'F' {
			result += int(s[i] - 'A' + 10)
		} else {
			return 0, &ParseError{"invalid hex character", i}
		}
	}
	return result, nil
}

func Parse(input string) (JSONValue, error) {
	parser := NewParser(input)
	return parser.Parse()
}