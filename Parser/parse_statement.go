package Parser

import (
	"fmt"
	"ion-go/AST"
	"ion-go/Token"
)

func (parser *Parser) parseStatementBlock() AST.Statement {
	var body []AST.Node
	parser.expect(Token.LEFT_CURLY)
	for !parser.consumeOnMatch(Token.RIGHT_CURLY) {
		if decl := parser.parseDeclaration(); decl != nil {
			body = append(body, decl)
			continue
		}

		if stmt := parser.parseStatement(); stmt != nil {
			body = append(body, stmt)
			continue
		}
	}

	return &AST.StatementBlock{
		Body: body,
	}
}

func (parser *Parser) parseAssignmentStatement() AST.Statement {
	tok := parser.peekNthToken(0)
	lhs := parser.parseExpression()
	parser.expect(Token.EQUALS)
	rhs := parser.parseExpression()
	if !parser.ctx.ParsingForIncrement {
		parser.expect(Token.SEMI_COLON)
	}

	return &AST.StatementAssignment{
		Tok: tok,
		LHS: lhs,
		RHS: rhs,
	}
}
func (parser *Parser) parseForStatement() AST.Statement {
	parser.expect(Token.FOR)
	parser.expect(Token.LEFT_PAREN)
	initializer := parser.parseVariableDeclaration()
	condition := parser.parseExpression()
	parser.expect(Token.SEMI_COLON)
	parser.ctx.ParsingForIncrement = true
	increment := parser.parseAssignmentStatement()
	parser.ctx.ParsingForIncrement = false
	parser.expect(Token.RIGHT_PAREN)
	block := parser.parseStatementBlock()

	return &AST.StatementFor{
		Initializer: initializer.(*AST.DeclarationVariable),
		Condition:   condition,
		Increment:   increment.(*AST.StatementAssignment),
		Block:       block.(*AST.StatementBlock),
	}
}
func (parser *Parser) parseWhileStatement() AST.Statement {
	parser.expect(Token.WHILE)
	parser.expect(Token.LEFT_PAREN)
	condition := parser.parseExpression()
	parser.expect(Token.RIGHT_PAREN)
	block := parser.parseStatementBlock()

	return &AST.StatementWhile{
		Condition: condition,
		Block:     block.(*AST.StatementBlock),
	}
}

func (parser *Parser) parseIfElseStatement() AST.Statement {
	parser.expect(Token.IF)
	parser.expect(Token.LEFT_PAREN)
	condition := parser.parseExpression()
	parser.expect(Token.RIGHT_PAREN)
	ifBlock := parser.parseStatementBlock()

	var elseBlock *AST.StatementBlock = nil
	if parser.consumeOnMatch(Token.ELSE) {
		elseBlock = parser.parseStatementBlock().(*AST.StatementBlock)
	}

	return &AST.StatementIfElse{
		Condition: condition,
		IfBlock:   ifBlock.(*AST.StatementBlock),
		ElseBlock: elseBlock,
	}
}

func (parser *Parser) parseStatement() AST.Statement {
	current := parser.peekNthToken(0)

	if current.Kind == Token.LEFT_CURLY {
		return parser.parseStatementBlock()
	} else if current.Kind == Token.IDENTIFIER {
		next := parser.peekNthToken(1)
		if next.Kind == Token.LEFT_PAREN {
			ident := parser.expect(Token.IDENTIFIER)
			arguments := parser.parseArguments()
			parser.expect(Token.SEMI_COLON)
			return &AST.SE_FunctionCall{
				Tok:       ident,
				Arguments: arguments,
			}
		}

		return parser.parseAssignmentStatement()
	} else if current.Kind == Token.PRINT || current.Kind == Token.PRINTLN {
		parser.expect(current.Kind)
		parser.expect(Token.LEFT_PAREN)
		expr := parser.parseExpression()
		parser.expect(Token.RIGHT_PAREN)
		parser.expect(Token.SEMI_COLON)

		return &AST.StatementPrint{
			IsNewLine: current.Kind == Token.PRINTLN,
			Expr:      expr,
		}
	} else if current.Kind == Token.RETURN {
		tok := parser.expect(Token.RETURN)
		expr := parser.parseExpression()
		parser.expect(Token.SEMI_COLON)

		return &AST.StatementReturn{
			Tok:  tok,
			Expr: expr,
		}
	} else if current.Kind == Token.BREAK {
		token := parser.expect(Token.BREAK)
		parser.expect(Token.SEMI_COLON)

		return &AST.StatementBreak{Tok: token}
	} else if current.Kind == Token.CONTINUE {
		token := parser.expect(Token.CONTINUE)
		parser.expect(Token.SEMI_COLON)

		return &AST.StatementContinue{Tok: token}
	} else if current.Kind == Token.FOR {
		return parser.parseForStatement()
	} else if current.Kind == Token.WHILE {
		return parser.parseWhileStatement()
	} else if current.Kind == Token.IF {
		return parser.parseIfElseStatement()
	} else if current.Kind == Token.DEFER {
		tok := parser.expect(Token.DEFER)

		if decl := parser.parseDeclaration(); decl != nil {
			panic(fmt.Sprintf("Line: %d | Declaration are not deferrable", current.Line))
		}

		if expr := parser.parseExpression(); expr != nil {
			if _, ok := expr.(AST.Deferrable); !ok {
				panic(fmt.Sprintf("Line: %d | This Expression is not deferrable", current.Line))
			}

			return &AST.StatementDefer{
				Tok:          tok,
				DeferredNode: expr.(AST.Deferrable),
			}
		}

		if stmt := parser.parseStatement(); stmt != nil {
			if _, ok := stmt.(AST.Deferrable); !ok {
				panic(fmt.Sprintf("Line: %d | This Statement is not deferrable", current.Line))
			}

			return &AST.StatementDefer{
				Tok:          tok,
				DeferredNode: stmt.(AST.Deferrable),
			}
		}
	}

	panic("INVALID STATEMENT!")
	return nil
}
