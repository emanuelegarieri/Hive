package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Decoder usage:")
		fmt.Fprintln(os.Stderr, `go run . "[5 #][5 -_]-[5 #]"`)
		os.Exit(1)
	}

	result, code := Decoder(os.Args[1])
	if code != 0 {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	fmt.Println(result)
}
