package AST

import "ion-go/Token"

type Statement interface {
	Node
	isStatement()
}

type StatementAssignment struct {
	Tok Token.Token
	LHS Expression
	RHS Expression
}

type StatementPrint struct {
	IsNewLine bool
	Expr      Expression
}

type StatementBlock struct {
	Body []Node
}

type StatementReturn struct {
	Tok  Token.Token
	Expr Expression
}

type StatementDefer struct {
	Tok          Token.Token
	DeferredNode Deferrable
}

type StatementBreak struct {
	Tok Token.Token
}

type StatementContinue struct {
	Tok Token.Token
}

type StatementFor struct {
	Initializer *DeclarationVariable
	Condition   Expression
	Increment   *StatementAssignment
	Block       *StatementBlock
}

type StatementWhile struct {
	Condition Expression
	Block     *StatementBlock
}

type StatementIfElse struct {
	Condition Expression
	IfBlock   *StatementBlock
	ElseBlock *StatementBlock
}

// Block
// Assignment
// VariableDeclaration
