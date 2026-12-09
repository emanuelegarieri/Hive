package main

import (
	"artProject/decoder"
	"artProject/server"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println()
		fmt.Fprintln(os.Stderr, "Decoder usage:")
		fmt.Fprintln(os.Stderr, `go run . "[5 #][5 -_]-[5 #]"`)
		os.Exit(1)
	}

	result, code := decoder.Decoder(os.Args[1])
	server.Start()
	switch code {
	case 0:
		fmt.Println(result)
		os.Exit(0)
	case 1:
		fmt.Fprint(os.Stderr, "Error\n")
		os.Exit(1)
	}
}
