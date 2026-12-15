package myhex

func Encode(src []byte) []byte {
	// Ogni posizione della tabella contiene la cifra hex corrispondente.
	const hextable = "0123456789abcdef"

	// Un byte diventa due caratteri, quindi serve il doppio dello spazio.
	result := make([]byte, len(src)*2)
	j := 0

	for _, v := range src {
		// Prendo i primi 4 bit e cerco la loro cifra nella tabella.
		result[j] = hextable[v>>4]

		// Con 15, cioè 00001111, tengo solo gli ultimi 4 bit.
		result[j+1] = hextable[v&15]

		// Ho scritto due caratteri, passo alla coppia successiva.
		j += 2
	}
	return result
}

func Decode(src []byte) ([]byte, bool) {
	const hextable = "0123456789abcdef"
	var check bool

	// Non c'è niente da convertire, ma va bene comunque.
	if len(src) == 0 {
		return []byte(""), true
	}

	// Mi servono coppie di caratteri: se sono dispari ne manca uno.
	if len(src)%2 != 0 {
		check = false
		return nil, check
	}

	check = true

	// Due caratteri diventano un byte, quindi basta metà dello spazio.
	result := make([]byte, len(src)/2)
	var j uint8
	var k uint8
	var count int

	// Leggo due caratteri alla volta.
	for q := 0; q < len(src); q += 2 {
		// Il primo deve essere una cifra hex valida, anche maiuscola.
		if src[q] >= '0' && src[q] <= '9' ||
			src[q] >= 'a' && src[q] <= 'f' ||
			src[q] >= 'A' && src[q] <= 'F' {

			for p, i := range hextable {
				// Cerco il carattere nella tabella.
				// Il +32 permette di trovare anche la versione maiuscola.
				if src[q] == byte(i) || src[q]+32 == byte(i) {
					// Mi serve la posizione nella tabella, non il carattere.
					j = byte(p)

					// Questo è il primo pezzo: lo porto nella metà sinistra.
					j <<= 4
				}
			}
		} else {
			// Carattere non valido: scarto tutto, anche eventuali byte già fatti.
			return nil, false
		}

		// Stesso controllo sul secondo carattere della coppia.
		if src[q+1] >= '0' && src[q+1] <= '9' ||
			src[q+1] >= 'a' && src[q+1] <= 'f' ||
			src[q+1] >= 'A' && src[q+1] <= 'F' {

			for p, i := range hextable {
				if src[q+1] == byte(i) || src[q+1]+32 == byte(i) {
					k = byte(p)

					// Unisco le due metà: ora ho ricostruito il byte intero.
					result[count] = j | k
					count++
				}
			}
		} else {
			return nil, false
		}
	}
	return result, check
}
