# Art Interface

The idea of this project is to give the Art Decoder a web interface instead of using only the terminal.

## Setup

You need Go installed on your computer and a web browser.

Clone the repository and open the project folder in your terminal. No external packages are needed.

## How to use it

Start the server:

```bash
go run . -server
```

Open http://localhost:8080 in your browser.

Write or paste an encoded string into the text area and press Decode. The decoded art will be displayed on the page.

## How it works

The server is written in Go and has three handlers:

- `/` to display the homepage.
- `/decoder` to receive and decode the input.
- `/static/` to serve the CSS file.

The homepage uses GET, while the HTML form uses POST to send the encoded string to the server.

The server uses the existing Decoder function and puts the result into the HTML template.

## Error handling

The server returns different HTTP status codes depending on what happens:

- 200: Homepage loaded.
- 202: Decoding successful.
- 400: Invalid encoded string.
- 404: Page not found.
- 405: Method not allowed.
- 500: Internal server error when loading the template.

## Testing

Start the server and open another terminal to run:

```bash
go test ./server -v -count=1
```

The tests check the homepage, successful decoding and invalid encoded strings.

## Additional features

The original command-line decoder is still available. The web interface uses an external CSS file and works without JavaScript.