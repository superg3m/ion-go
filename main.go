package main

import (
	"fmt"
	"ion-go/Interpreter"
	"ion-go/JSON"
	"ion-go/Lexer"
	"ion-go/Parser"
	"ion-go/TypeChecker"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		panic("ion-go.exe <source_file>")
	}

	tokenStream := Lexer.GenerateTokenStream(os.Args[1])
	for i := 0; i < len(tokenStream); i++ {
		token := tokenStream[i]
		tokenType, tokenValue := token.Kind, token.Lexeme
		fmt.Print("Type: ", tokenType, "(", tokenValue, ") | Line:", token.Line, "\n")
	}

	program := Parser.ParseProgram(tokenStream)
	//fmt.Printf("%+v\n", program)

	TypeChecker.TypeCheckProgram(program)
	JSON.PrettyPrint(program)
	Interpreter.InterpretProgram(program)
}
