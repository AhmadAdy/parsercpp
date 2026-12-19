package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "testcases/example.cpp"
	if len(os.Args) >= 2 {
		path = os.Args[1]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		os.Exit(1)
	}

	strs := Split(string(data))

	tokens, ok := MultiDFA(strs)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(tokens))
	for i, t := range tokens {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}
