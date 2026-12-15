package server

import (
	"net/http"
	"testing"
)

func TestHomepage(t *testing.T) {
	response, err := http.Get("http://localhost:8080/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Errorf("Expected 200, got %d", response.StatusCode)
	}
}

func TestDecoder(t *testing.T) {
	response, err := http.PostForm(
		"http://localhost:8080/decoder",
		map[string][]string{"encoded": {"[5 #]"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusAccepted {
		t.Errorf("Expected 202, got %d", response.StatusCode)
	}
}

func TestInvalidDecoder(t *testing.T) {
	response, err := http.PostForm(
		"http://localhost:8080/decoder",
		map[string][]string{"encoded": {"[abc #]"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", response.StatusCode)
	}
}
