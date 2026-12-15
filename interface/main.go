package main

import (
	"fmt"
	"interface/decoder"
	"interface/server"
	"io"
	"os"
)

func main() {
	var input string
	var operation string
	var result string
	var code int

	// Start server
	if len(os.Args) == 2 && os.Args[1] == "-server" {
		server.Start()
		return
	}

	// Read input from arguments or stdin
	switch len(os.Args) {
	case 3:
		input = os.Args[1]
		operation = os.Args[2]

	case 2:
		operation = os.Args[1]

		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		input = string(data)

	default:
		fmt.Fprintln(os.Stderr, "Decoder usage:")
		fmt.Fprintln(os.Stderr, `go run . "[5 #]" decode`)
		fmt.Fprintln(os.Stderr, `go run . "#####" encode`)
		fmt.Fprintln(os.Stderr, `go run . decode < input.txt`)
		fmt.Fprintln(os.Stderr, `go run . encode < input.txt`)
		fmt.Fprintln(os.Stderr, `go run . -server`)
		os.Exit(1)
	}

	// Select operation
	switch operation {
	case "decode":
		result, code = decoder.Decoder(input)

	case "encode":
		result, code = decoder.Encoder(input)

	default:
		fmt.Fprintln(os.Stderr, "Invalid operation")
		os.Exit(1)
	}

	// Handle result
	switch code {
	case 0:
		fmt.Println(result)
		os.Exit(0)

	case 1:
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
}
