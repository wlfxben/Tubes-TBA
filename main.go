package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func printResult(code string) {
	lexemes := Split(code)
	tokens, accepted := MultiDFA(lexemes)

	if !accepted {
		fmt.Println("Syntax Error")
		return
	}

	var tokenStrings []string
	for _, t := range tokens {
		tokenStrings = append(tokenStrings, string(t))
	}
	fmt.Printf("[%s]\n", strings.Join(tokenStrings, ", "))
}

func main() {
	if len(os.Args) >= 2 {
		content, err := os.ReadFile(os.Args[1])
		if err != nil {
			fmt.Printf("Gagal membaca file: %v\n", err)
			os.Exit(1)
		}
		printResult(string(content))
		return
	}

	fmt.Print("Masukkan kode C++: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		printResult(scanner.Text())
	}
}