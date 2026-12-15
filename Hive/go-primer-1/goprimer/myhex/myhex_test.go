package myhex

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestEncode(t *testing.T) {
	// Provo input vuoti, valori ai limiti, sequenze e testo.
	cases := [][]byte{
		nil,
		{},
		{0},
		{1},
		{15},
		{16},
		{127},
		{128},
		{255},
		{0xDE, 0xAD},
		{0x1D, 0x21},
		{0, 255},
		{0, 1, 15, 16, 127, 128, 254, 255},
		[]byte("hello"),
		[]byte("0123456789abcdef"),
	}

	for _, x := range cases {
		got := Encode(x)

		// La versione standard vuole uno spazio dove scrivere.
		dst := make([]byte, hex.EncodedLen(len(x)))

		// Il risultato finisce dentro dst.
		// Il numero di byte scritti qui non mi serve.
		hex.Encode(dst, x)

		// Le slice non si confrontano con ==: confronto il contenuto.
		if !bytes.Equal(got, dst) {
			t.Errorf("Encode(%x) = got %q; want %q", x, got, dst)
		}
	}
}

func TestDecode(t *testing.T) {
	// Provo anche maiuscole, minuscole e input che devono fallire.
	cases := [][]byte{
		nil,
		{},
		[]byte("00"),
		[]byte("ff"),
		[]byte("DEAD"),
		[]byte("dead"),
		[]byte("DeAd"),
		[]byte("0123456789abcdef"),
		[]byte("a"),
		[]byte("abc"),
		[]byte("zz"),
		[]byte("gd"),
		[]byte("dg"),
		[]byte("dezz"),
		[]byte("de ad"),
	}

	for _, x := range cases {
		got, ok := Decode(x)

		// Preparo lo spazio per la versione standard.
		dst := make([]byte, hex.DecodedLen(len(x)))

		// n dice quanti byte ha scritto, err dice se qualcosa è andato storto.
		n, err := hex.Decode(dst, x)

		if err != nil {
			// La standard può lasciare un risultato parziale.
			// La mia invece deve scartare tutto e restituire nil, false.
			if ok || got != nil {
				t.Errorf("Decode(%q) = got %x, ok %v; want nil, false", x, got, ok)
			}

			// Questo caso è finito, passo al prossimo.
			continue
		}

		// Tengo solo i byte effettivamente scritti dalla standard.
		want := dst[:n]

		// Devono essere giusti sia il contenuto sia il bool di successo.
		if !ok || !bytes.Equal(got, want) {
			t.Errorf("Decode(%q) = got %x, ok %v; want %x, true", x, got, ok, want)
		}
	}
}
