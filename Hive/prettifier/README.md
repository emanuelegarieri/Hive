# Itinerary Prettifier

A command-line tool that reads an itinerary, converts recognised airport codes and ISO date/time tokens, and writes the result to an output text file.

## Run

From this directory:

```text
go run . ./input.txt ./output.txt ./airport-lookup.csv
```

Run `go run . -h` to display usage. The tool uses only the Go standard library.

## Input conversions

- `#HAJ` is an IATA code; `##EDDW` is an ICAO code. Recognised codes become airport names from the supplied lookup CSV. Unknown codes stay unchanged.
- `D(2022-05-09T08:07Z)` becomes `09 May 2022`.
- `T12(2069-04-24T19:18-02:00)` becomes `07:18PM (-02:00)`.
- `T24(2032-07-17T04:08+13:00)` becomes `04:08 (+13:00)`.
- Unrecognised or malformed date/time tokens stay unchanged. Vertical whitespace becomes newlines, and runs of blank lines are reduced to one blank line.

Other text is preserved. The program does not require labels such as “Departure” or “Arrival” around tokens.

## Airport lookup

Pass the CSV path as the third argument. The expected columns, in order, are `name,iso_country,municipality,icao_code,iata_code,coordinates`. Every cell must be non-empty. The lookup is read when the program runs.

If the input or lookup cannot be opened, or the lookup is malformed, the program prints the corresponding error and exits without creating or replacing the output. An output write failure is reported as `Output not created.`

## Tests

Run `go test ./...` from this directory. `main_test.go` covers the parsing and lookup functions separately, then checks file handling and command-line usage.
