package server

import (
	"net/http"
	"testing"
)

// TestHomepage verifies that the homepage returns status 200.
func TestHomepage(t *testing.T) {
	response, err := http.Get("http://localhost:8080/")
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		t.Errorf("GET / = %d, want %d",
			response.StatusCode, http.StatusOK)
	}
}

// TestDecoder verifies the HTTP status returned for encoded input.
func TestDecoder(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"[5 #]", http.StatusAccepted},
		{"[abc #]", http.StatusBadRequest},
	}

	for _, c := range cases {
		response, err := http.PostForm(
			"http://localhost:8080/decoder",
			map[string][]string{"encoded": {c.input}},
		)
		if err != nil {
			t.Error(err)
			continue
		}

		if response.StatusCode != c.want {
			t.Errorf("POST /decoder (%q) = %d, want %d",
				c.input, response.StatusCode, c.want)
		}

		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}
}
