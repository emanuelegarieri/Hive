package main

import (
	"artProject/decoder"
	"artProject/server"
	"fmt"
	"os"
)

func main() {
	var result string
	var code int

	// put stdin
	if os.Args[1] == "-server" {
		server.Start()
		return
	}

	if len(os.Args) != 3 {
		fmt.Println()
		fmt.Fprintln(os.Stderr, "Decoder usage:")
		fmt.Fprintln(os.Stderr, `go run . "[5 #][5 -_]-[5 #]" decode`)
		fmt.Fprintln(os.Stderr, `go run . "#####-_-_-_-_-_-#####" encode`)
		fmt.Fprintln(os.Stderr, `go run . -server`)
		os.Exit(1)
	}

	if os.Args[2] == "decode" {
		result, code = decoder.Decoder(os.Args[1])
	}

	if os.Args[2] == "encode" {
		result, code = decoder.Encoder(os.Args[1])
	}

	switch code {
	case 0:
		fmt.Println(result)
		os.Exit(0)
	case 1:
		fmt.Fprint(os.Stderr, "Error\n")
		os.Exit(1)
	}
}
