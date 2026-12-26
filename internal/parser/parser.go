package parser

import (
	"fmt"

	"github.com/namma-kannada/namma/internal/ast"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/token"
)

type Parser struct {
	tokens  []token.Token
	source  string
	current int
}

func Parse(tokens []token.Token, source string) (*ast.Program, *diag.NammaError) {
	p := &Parser{tokens: tokens, source: source}
	return p.parseProgram()
}

func (p *Parser) parseProgram() (*ast.Program, *diag.NammaError) {
	prog := &ast.Program{}
	p.skipNewlines()
	for !p.isAtEnd() {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		prog.Statements = append(prog.Statements, stmt)
		p.skipNewlines()
	}
	return prog, nil
}

func (p *Parser) parseStatement() (ast.Stmt, *diag.NammaError) {
	tok := p.peek()
	switch tok.Type {
	case token.IDU:
		return p.parseVarDecl()
	case token.ONDVELE:
		return p.parseIf()
	case token.IRUVAVAREGU:
		return p.parseWhile()
	case token.PRATI:
		return p.parseFor()
	case token.KELSA:
		return p.parseFuncDef()
	case token.VAPAS:
		return p.parseReturn()
	case token.NILLISU:
		return p.parseBreak()
	case token.MUNDUVARI:
		return p.parseContinue()
	case token.INDENT:
		return nil, diag.New(diag.ParseError, "ಇಲ್ಲಿ ಅನಿರೀಕ್ಷಿತ ಇಂಡೆಂಟೇಶನ್ (ಸ್ಪೇಸ್) ಇದೆ.", "Unexpected indentation here.", tok.Line, tok.Col, p.source)
	case token.DEDENT:
		return nil, diag.New(diag.ParseError, "ಇಲ್ಲಿ ಅನಿರೀಕ್ಷಿತ ಬ್ಲಾಕ್ ಅಂತ್ಯ ಇದೆ.", "Unexpected dedent here.", tok.Line, tok.Col, p.source)
	default:
		return p.parseExprOrAssign()
	}
}

func (p *Parser) parseVarDecl() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	nameTok, err := p.consume(token.IDENTIFIER, "'ಇದು' / 'idu' ನಂತರ ವೇರಿಯಬಲ್ ಹೆಸರು ಬೇಕು.", "Expected a variable name after 'idu'.")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.EQUAL, fmt.Sprintf("ವೇರಿಯಬಲ್ '%s' ನಂತರ '=' ಚಿಹ್ನೆ ಬೇಕು.", nameTok.Lexeme), fmt.Sprintf("Expected '=' after variable name '%s'.", nameTok.Lexeme)); err != nil {
		return nil, err
	}
	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.consumeEndOfLine(); err != nil {
		return nil, err
	}
	return &ast.VarDeclStmt{Name: nameTok.Lexeme, Value: val, Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseIf() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.COLON, "'ಒಂದುವೇಳೆ' / 'ondvele' ಷರತ್ತಿನ ನಂತರ ':' ಬೇಕು.", "Expected ':' after 'ondvele' condition."); err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	var elifs []ast.ElifBranch
	for p.check(token.ATHAVA_ONDVELE) {
		et := p.advance()
		ec, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(token.COLON, "'ಅಥವಾ_ಒಂದುವೇಳೆ' / 'athava_ondvele' ಷರತ್ತಿನ ನಂತರ ':' ಬೇಕು.", "Expected ':' after 'athava_ondvele' condition."); err != nil {
			return nil, err
		}
		eb, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		elifs = append(elifs, ast.ElifBranch{Condition: ec, Body: eb, Line: et.Line, Col: et.Col})
	}

	var elseBody []ast.Stmt
	if p.check(token.ILLANDRE) {
		p.advance()
		if _, err := p.consume(token.COLON, "'ಇಲ್ಲಂದ್ರೆ' / 'illandre' ನಂತರ ':' ಬೇಕು.", "Expected ':' after 'illandre'."); err != nil {
			return nil, err
		}
		elseBody, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}

	return &ast.IfStmt{
		Condition:    cond,
		Body:         body,
		ElifBranches: elifs,
		ElseBody:     elseBody,
		Line:         kw.Line,
		Col:          kw.Col,
	}, nil
}

func (p *Parser) parseWhile() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.COLON, "'ಇರುವವರೆಗೆ' / 'iruvavaregu' ಷರತ್ತಿನ ನಂತರ ':' ಬೇಕು.", "Expected ':' after 'iruvavaregu' condition."); err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStmt{Condition: cond, Body: body, Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseFor() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	varTok, err := p.consume(token.IDENTIFIER, "'ಪ್ರತಿ' / 'prati' ನಂತರ ಲೂಪ್ ವೇರಿಯಬಲ್ ಹೆಸರು ಬೇಕು.", "Expected a loop variable name after 'prati'.")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.OLAGE, "'ಪ್ರತಿ' ಲೂಪ್‌ನಲ್ಲಿ ವೇರಿಯಬಲ್ ನಂತರ 'ಒಳಗೆ' / 'olage' ಬೇಕು.", "Expected 'olage' after loop variable in 'prati' statement."); err != nil {
		return nil, err
	}
	iterExpr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.COLON, "'ಪ್ರತಿ ... ಒಳಗೆ' ನಂತರ ':' ಬೇಕು.", "Expected ':' after 'prati ... olage' iterable."); err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.ForStmt{VarName: varTok.Lexeme, Iterable: iterExpr, Body: body, Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseFuncDef() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	nameTok, err := p.consume(token.IDENTIFIER, "'ಕೆಲಸ' / 'ಕಾರ್ಯ' / 'kelsa' ನಂತರ ಕಾರ್ಯದ ಹೆಸರು ಬೇಕು.", "Expected a function name after 'kelsa'.")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.LPAREN, fmt.Sprintf("ಕಾರ್ಯ '%s' ನಂತರ '(' ಬೇಕು.", nameTok.Lexeme), fmt.Sprintf("Expected '(' after function name '%s'.", nameTok.Lexeme)); err != nil {
		return nil, err
	}
	var params []string
	if !p.check(token.RPAREN) {
		for {
			pt, err := p.consume(token.IDENTIFIER, "ಪ್ಯಾರಾಮೀಟರ್ ಹೆಸರು ಬೇಕು.", "Expected a parameter name.")
			if err != nil {
				return nil, err
			}
			params = append(params, pt.Lexeme)
			if !p.match(token.COMMA) {
				break
			}
		}
	}
	if _, err := p.consume(token.RPAREN, "ಪ್ಯಾರಾಮೀಟರ್ ಪಟ್ಟಿಯ ನಂತರ ')' ಬೇಕು.", "Expected ')' after parameter list."); err != nil {
		return nil, err
	}
	if _, err := p.consume(token.COLON, "ಕಾರ್ಯ ವ್ಯಾಖ್ಯಾನದ ಕೊನೆಯಲ್ಲಿ ':' ಬೇಕು.", "Expected ':' after function signature."); err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.FuncDefStmt{Name: nameTok.Lexeme, Params: params, Body: body, Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseReturn() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	var val ast.Expr
	if !p.check(token.NEWLINE) && !p.check(token.EOF) && !p.check(token.DEDENT) {
		var err *diag.NammaError
		val, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	if err := p.consumeEndOfLine(); err != nil {
		return nil, err
	}
	return &ast.ReturnStmt{Value: val, Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseBreak() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	if err := p.consumeEndOfLine(); err != nil {
		return nil, err
	}
	return &ast.BreakStmt{Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseContinue() (ast.Stmt, *diag.NammaError) {
	kw := p.advance()
	if err := p.consumeEndOfLine(); err != nil {
		return nil, err
	}
	return &ast.ContinueStmt{Line: kw.Line, Col: kw.Col}, nil
}

func (p *Parser) parseExprOrAssign() (ast.Stmt, *diag.NammaError) {
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.check(token.EQUAL) || p.check(token.PLUS_EQUAL) || p.check(token.MINUS_EQUAL) {
		opTok := p.advance()
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.consumeEndOfLine(); err != nil {
			return nil, err
		}
		line, col := expr.Pos()
		if id, ok := expr.(*ast.Identifier); ok {
			return &ast.AssignStmt{Name: id.Name, Operator: opTok.Lexeme, Value: val, Line: line, Col: col}, nil
		}
		if idx, ok := expr.(*ast.IndexExpr); ok {
			return &ast.IndexAssignStmt{Target: idx.Target, Index: idx.Index, Operator: opTok.Lexeme, Value: val, Line: line, Col: col}, nil
		}
		return nil, diag.New(diag.ParseError, "ಇಲ್ಲಿ ಮೌಲ್ಯವನ್ನು ನಿಯೋಜಿಸಲು (assign) ಸಾಧ್ಯವಿಲ್ಲ.", "Invalid assignment target.", opTok.Line, opTok.Col, p.source)
	}
	if err := p.consumeEndOfLine(); err != nil {
		return nil, err
	}
	line, col := expr.Pos()
	return &ast.ExprStmt{Expr: expr, Line: line, Col: col}, nil
}

func (p *Parser) parseBlock() ([]ast.Stmt, *diag.NammaError) {
	if _, err := p.consume(token.NEWLINE, "':' ನಂತರ ಹೊಸ ಸಾಲು ಮತ್ತು ಇಂಡೆಂಟೆಡ್ ಬ್ಲಾಕ್ ಬೇಕು.", "Expected a newline before indented block."); err != nil {
		return nil, err
	}
	p.skipNewlines()
	if !p.check(token.INDENT) {
		tok := p.peek()
		return nil, diag.New(diag.ParseError, "':' ನಂತರ 4 ಸ್ಪೇಸ್ ಇಂಡೆಂಟ್ ಮಾಡಿದ ಕೋಡ್ ಬ್ಲಾಕ್ ಬೇಕು.", "Expected an indented block after ':'.", tok.Line, tok.Col, p.source)
	}
	p.advance() // INDENT

	var stmts []ast.Stmt
	p.skipNewlines()
	for !p.check(token.DEDENT) && !p.isAtEnd() {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)
		p.skipNewlines()
	}
	if p.check(token.DEDENT) {
		p.advance()
	}
	if len(stmts) == 0 {
		tok := p.peek()
		return nil, diag.New(diag.ParseError, "ಖಾಲಿ ಕೋಡ್ ಬ್ಲಾಕ್ ಅನುಮತಿಸಲಾಗುವುದಿಲ್ಲ.", "Block cannot be empty.", tok.Line, tok.Col, p.source)
	}
	return stmts, nil
}

func (p *Parser) parseExpression() (ast.Expr, *diag.NammaError) {
	return p.parseOr()
}

func (p *Parser) parseOr() (ast.Expr, *diag.NammaError) {
	expr, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.check(token.ATHAVA) {
		op := p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		expr = &ast.LogicalExpr{Operator: "athava", Left: expr, Right: right, Line: op.Line, Col: op.Col}
	}
	return expr, nil
}

func (p *Parser) parseAnd() (ast.Expr, *diag.NammaError) {
	expr, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.check(token.MATTU) {
		op := p.advance()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		expr = &ast.LogicalExpr{Operator: "mattu", Left: expr, Right: right, Line: op.Line, Col: op.Col}
	}
	return expr, nil
}

func (p *Parser) parseNot() (ast.Expr, *diag.NammaError) {
	if p.check(token.ALLA) {
		op := p.advance()
		operand, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Operator: "alla", Operand: operand, Line: op.Line, Col: op.Col}, nil
	}
	return p.parseComparison()
}

func (p *Parser) parseComparison() (ast.Expr, *diag.NammaError) {
	expr, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.check(token.EQUAL_EQUAL) || p.check(token.BANG_EQUAL) ||
		p.check(token.LESS) || p.check(token.LESS_EQUAL) ||
		p.check(token.GREATER) || p.check(token.GREATER_EQUAL) {
		op := p.advance()
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpr{Operator: op.Lexeme, Left: expr, Right: right, Line: op.Line, Col: op.Col}
	}
	return expr, nil
}

func (p *Parser) parseTerm() (ast.Expr, *diag.NammaError) {
	expr, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	for p.check(token.PLUS) || p.check(token.MINUS) {
		op := p.advance()
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpr{Operator: op.Lexeme, Left: expr, Right: right, Line: op.Line, Col: op.Col}
	}
	return expr, nil
}

func (p *Parser) parseFactor() (ast.Expr, *diag.NammaError) {
	expr, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.check(token.STAR) || p.check(token.SLASH) || p.check(token.PERCENT) {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		expr = &ast.BinaryExpr{Operator: op.Lexeme, Left: expr, Right: right, Line: op.Line, Col: op.Col}
	}
	return expr, nil
}

func (p *Parser) parseUnary() (ast.Expr, *diag.NammaError) {
	if p.check(token.MINUS) {
		op := p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Operator: "-", Operand: operand, Line: op.Line, Col: op.Col}, nil
	}
	return p.parsePostfix()
}

func (p *Parser) parsePostfix() (ast.Expr, *diag.NammaError) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		if p.check(token.LPAREN) {
			paren := p.advance()
			var args []ast.Expr
			if !p.check(token.RPAREN) {
				for {
					arg, err := p.parseExpression()
					if err != nil {
						return nil, err
					}
					args = append(args, arg)
					if !p.match(token.COMMA) {
						break
					}
				}
			}
			if _, err := p.consume(token.RPAREN, "ಕಾರ್ಯ ಕರೆಯ ಕೊನೆಯಲ್ಲಿ ')' ಬೇಕು.", "Expected ')' after function arguments."); err != nil {
				return nil, err
			}
			expr = &ast.CallExpr{Callee: expr, Args: args, Line: paren.Line, Col: paren.Col}
		} else if p.check(token.LBRACKET) {
			bracket := p.advance()
			idx, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if _, err := p.consume(token.RBRACKET, "ಇಂಡೆಕ್ಸ್ ನಂತರ ']' ಬೇಕು.", "Expected ']' after index expression."); err != nil {
				return nil, err
			}
			expr = &ast.IndexExpr{Target: expr, Index: idx, Line: bracket.Line, Col: bracket.Col}
		} else {
			break
		}
	}
	return expr, nil
}

func (p *Parser) parsePrimary() (ast.Expr, *diag.NammaError) {
	tok := p.peek()
	switch tok.Type {
	case token.NUMBER:
		p.advance()
		return &ast.NumberLit{Value: tok.NumVal, Line: tok.Line, Col: tok.Col}, nil
	case token.STRING:
		p.advance()
		return &ast.StringLit{Value: tok.Lexeme, Line: tok.Line, Col: tok.Col}, nil
	case token.SARI:
		p.advance()
		return &ast.BoolLit{Value: true, Line: tok.Line, Col: tok.Col}, nil
	case token.TAPPU:
		p.advance()
		return &ast.BoolLit{Value: false, Line: tok.Line, Col: tok.Col}, nil
	case token.KHALI:
		p.advance()
		return &ast.NullLit{Line: tok.Line, Col: tok.Col}, nil
	case token.IDENTIFIER:
		p.advance()
		return &ast.Identifier{Name: tok.Lexeme, Line: tok.Line, Col: tok.Col}, nil
	case token.LPAREN:
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(token.RPAREN, "ಮುಚ್ಚದ '(' ಬ್ರಾಕೆಟ್ ಇದೆ — ')' ಬೇಕು.", "Unclosed '(': expected ')'."); err != nil {
			return nil, err
		}
		return expr, nil
	case token.LBRACKET:
		start := p.advance()
		var elems []ast.Expr
		if !p.check(token.RBRACKET) {
			for {
				if p.check(token.RBRACKET) {
					break
				}
				el, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				elems = append(elems, el)
				if !p.match(token.COMMA) {
					break
				}
			}
		}
		if _, err := p.consume(token.RBRACKET, "ಪಟ್ಟಿಯ (List) ಕೊನೆಯಲ್ಲಿ ']' ಬೇಕು.", "Unclosed '[': expected ']'."); err != nil {
			return nil, err
		}
		return &ast.ListLit{Elements: elems, Line: start.Line, Col: start.Col}, nil
	case token.LBRACE:
		start := p.advance()
		var entries []ast.DictEntry
		if !p.check(token.RBRACE) {
			for {
				if p.check(token.RBRACE) {
					break
				}
				k, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				if _, err := p.consume(token.COLON, "ಶಬ್ದಕೋಶದಲ್ಲಿ (Dict) ಕೀಲಿ ನಂತರ ':' ಬೇಕು.", "Expected ':' after dictionary key."); err != nil {
					return nil, err
				}
				v, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				entries = append(entries, ast.DictEntry{Key: k, Value: v})
				if !p.match(token.COMMA) {
					break
				}
			}
		}
		if _, err := p.consume(token.RBRACE, "ಶಬ್ದಕೋಶದ (Dict) ಕೊನೆಯಲ್ಲಿ '}' ಬೇಕು.", "Unclosed '{': expected '}'."); err != nil {
			return nil, err
		}
		return &ast.DictLit{Entries: entries, Line: start.Line, Col: start.Col}, nil
	default:
		label := tok.Lexeme
		if label == "" {
			label = string(tok.Type)
		}
		return nil, diag.New(
			diag.ParseError,
			fmt.Sprintf("ಇಲ್ಲಿ ಮೌಲ್ಯ ಅಥವಾ ಅಭಿವ್ಯಕ್ತಿ ಬೇಕಾಗಿತ್ತು, ಆದರೆ '%s' ಸಿಕ್ಕಿದೆ.", label),
			fmt.Sprintf("Expected an expression, but found '%s'.", label),
			tok.Line,
			tok.Col,
			p.source,
		)
	}
}

func (p *Parser) skipNewlines() {
	for p.check(token.NEWLINE) {
		p.advance()
	}
}

func (p *Parser) consumeEndOfLine() *diag.NammaError {
	if p.check(token.NEWLINE) {
		p.advance()
		return nil
	}
	if p.check(token.EOF) || p.check(token.DEDENT) {
		return nil
	}
	tok := p.peek()
	label := tok.Lexeme
	if label == "" {
		label = string(tok.Type)
	}
	return diag.New(
		diag.ParseError,
		fmt.Sprintf("ಹೇಳಿಕೆಯ ಕೊನೆಯಲ್ಲಿ ಅನಿರೀಕ್ಷಿತ '%s' ಸಿಕ್ಕಿದೆ.", label),
		fmt.Sprintf("Unexpected '%s' at end of statement.", label),
		tok.Line,
		tok.Col,
		p.source,
	)
}

func (p *Parser) consume(tt token.TokenType, knMsg, enMsg string) (token.Token, *diag.NammaError) {
	if p.check(tt) {
		return p.advance(), nil
	}
	tok := p.peek()
	return token.Token{}, diag.New(diag.ParseError, knMsg, enMsg, tok.Line, tok.Col, p.source)
}

func (p *Parser) match(tt token.TokenType) bool {
	if p.check(tt) {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) check(tt token.TokenType) bool {
	return p.peek().Type == tt
}

func (p *Parser) advance() token.Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.tokens[p.current-1]
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == token.EOF
}

func (p *Parser) peek() token.Token {
	return p.tokens[p.current]
}
