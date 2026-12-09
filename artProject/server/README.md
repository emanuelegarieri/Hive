# Art Decoder

A command-line tool that expands run-length encoded text into text-based art.

## Requirements

Go installed. The project uses only the Go standard library.

## Usage

Run the tool from this directory with one encoded string:

```text
go run . "[5 #][5 -_]-[5 #]"
```

Output:

```text
#####-_-_-_-_-_-#####
```

## Encoding format

A group has the form `[count text]`. The count is a non-negative whole number. A single space separates it from the text to repeat; any additional spaces belong to that text.

For example, `ABC[3 de]FG` becomes `ABCdededeFG`. Groups may be adjacent. Text outside groups, including newlines, is copied unchanged.

## Errors

An incorrect number of arguments displays the usage and exits with code `1`. A malformed group displays `Error` and exits with code `1`.

Groups are malformed when the count is invalid, the separating space or text is missing, or brackets are unbalanced or nested.

## Tests

Run `go test ./...` from this directory. The decoder tests cover short strings and multiline art.