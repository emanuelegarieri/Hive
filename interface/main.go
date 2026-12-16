// Package main provides the CLI and web interface.
package main

import (
	"fmt"
	"io"
	"os"

	"interface/decoder"
	"interface/server"
)

func main() {
	var input string
	var operation string
	var result string
	var code int

	if len(os.Args) == 2 && os.Args[1] == "-server" {
		server.Start()
		return
	}

	switch len(os.Args) {
	case 3:
		input = os.Args[1]
		operation = os.Args[2]

	case 2:
		operation = os.Args[1]

		if operation != "encode" && operation != "decode" {
			usage()
		}

		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		input = string(data)

	default:
		usage()
	}

	switch operation {
	case "decode":
		result, code = decoder.Decode(input)

	case "encode":
		result, code = decoder.Encode(input)

	default:
		usage()
	}

	if code != 0 {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	fmt.Println(result)
}

func usage() {
	fmt.Fprintln(os.Stderr, "Decoder usage:")
	fmt.Fprintln(os.Stderr, `go run . "[6 #]" decode`)
	fmt.Fprintln(os.Stderr, `go run . "######" encode`)
	fmt.Fprintln(os.Stderr, `go run . decode < input.txt`)
	fmt.Fprintln(os.Stderr, `go run . encode < input.txt`)
	fmt.Fprintln(os.Stderr, `go run . -server`)
	os.Exit(1)
}
