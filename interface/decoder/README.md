# Art Decoder

The idea of this project is to take an encoded string and convert it into text-based art using Go.

## Setup

You need Go installed on your computer. Clone the repository and open the project folder in your terminal.

No external packages are needed.

## How to use it

Run the program with one argument containing the encoded string.

```bash
go run . "[5 #][5 -_]-[5 #]"
```

The result will be:

```text
#####-_-_-_-_-_-#####
```

## How it works

The decoder looks for groups inside square brackets. The first number tells us how many times we need to repeat the string after the first space.

Everything outside the brackets is copied without changes, including spaces and newlines.

If the number is zero, nothing is added to the result.

## Error handling

The program checks the number of arguments and displays the usage instructions if needed.

If something is wrong with the encoded string, the program prints `Error` and exits with code 1.

## Testing

To test the decoder, run:

```bash
go test ./decoder -v
```

The tests compare the decoded strings with the expected results, including multiline art.

## Bonuses

No additional bonuses have been implemented.