package decoder

import "testing"

// TestDecode verifies the expansion of valid encoded text.
func TestDecode(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"[5 #][5 -_]-[5 #]", "#####-_-_-_-_-_-#####"},
		{"ABC[10 D]EFG", "ABCDDDDDDDDDDEFG"},
		{"", ""},
		{"ABC", "ABC"},
		{"[0 a]", ""},
		{"[1 a]", "a"},
		{"[6 è]", "èèèèèè"},
		{"[6  ]", "      "},
		{"[6 a]\n[6 b]", "aaaaaa\nbbbbbb"},
		{`[18  ][7 l][19  ][7 h]
[18  ]l[5 :]l[19  ]h[5 :]h
[18  ]l[5 :]l[19  ]h[5 :]h
[18  ]l[5 :]l[19  ]h[5 :]h
  [13 a][4  ]l[4 :]l[5 p][3  ][9 p][3  ]h[4 :]h [5 h][9  ][13 a]
  a[12 :]a[3  ]l[4 :]lp[4 :][3 p][9 :]p  h[4 :]hh[5 :][3 h][6  ]a[12 :]a
  [9 a][5 :]a  l[4 :]lp[17 :]p h[14 :]hh[4  ][9 a][5 :]a
[11  ]a[4 :]a  l[4 :]lpp[6 :][5 p][6 :]ph[7 :][3 h][6 :]h[12  ]a[4 :]a
[4  ][7 a][5 :]a  l[4 :]l p[5 :]p[5  ]p[5 :]ph[6 :]h[3  ]h[6 :]h[4  ][7 a][5 :]a
  aa[12 :]a  l[4 :]l p[5 :]p[5  ]p[5 :]ph[5 :]h[5  ]h[5 :]h  aa[12 :]a
 a[4 :][4 a][6 :]a  l[4 :]l p[5 :]p[5  ]p[5 :]ph[5 :]h[5  ]h[5 :]h a[4 :][4 a][6 :]a
a[4 :]a[4  ]a[5 :]a  l[4 :]l p[5 :]p[4  ]p[6 :]ph[5 :]h[5  ]h[5 :]ha[4 :]a[4  ]a[5 :]a
a[4 :]a[4  ]a[5 :]a l[6 :]lp[5 :][5 p][7 :]ph[5 :]h[5  ]h[5 :]ha[4 :]a[4  ]a[5 :]a
a[5 :][4 a][6 :]a l[6 :]lp[16 :]p h[5 :]h[5  ]h[5 :]ha[5 :][4 a][6 :]a
 a[10 :]aa[3 :]al[6 :]lp[14 :]pp  h[5 :]h[5  ]h[5 :]h a[10 :]aa[3 :]a
  [10 a]  [4 a][8 l]p[6 :][8 p][4  ][7 h][5  ][7 h]  [10 a]  [4 a]
[26  ]p[5 :]p
[26  ]p[5 :]p
[25  ]p[7 :]p
[25  ]p[7 :]p
[25  ]p[7 :]p
[25  ][9 p]`,
			`                  lllllll                   hhhhhhh
                  l:::::l                   h:::::h
                  l:::::l                   h:::::h
                  l:::::l                   h:::::h
  aaaaaaaaaaaaa    l::::lppppp   ppppppppp   h::::h hhhhh         aaaaaaaaaaaaa
  a::::::::::::a   l::::lp::::ppp:::::::::p  h::::hh:::::hhh      a::::::::::::a
  aaaaaaaaa:::::a  l::::lp:::::::::::::::::p h::::::::::::::hh    aaaaaaaaa:::::a
           a::::a  l::::lpp::::::ppppp::::::ph:::::::hhh::::::h            a::::a
    aaaaaaa:::::a  l::::l p:::::p     p:::::ph::::::h   h::::::h    aaaaaaa:::::a
  aa::::::::::::a  l::::l p:::::p     p:::::ph:::::h     h:::::h  aa::::::::::::a
 a::::aaaa::::::a  l::::l p:::::p     p:::::ph:::::h     h:::::h a::::aaaa::::::a
a::::a    a:::::a  l::::l p:::::p    p::::::ph:::::h     h:::::ha::::a    a:::::a
a::::a    a:::::a l::::::lp:::::ppppp:::::::ph:::::h     h:::::ha::::a    a:::::a
a:::::aaaa::::::a l::::::lp::::::::::::::::p h:::::h     h:::::ha:::::aaaa::::::a
 a::::::::::aa:::al::::::lp::::::::::::::pp  h:::::h     h:::::h a::::::::::aa:::a
  aaaaaaaaaa  aaaallllllllp::::::pppppppp    hhhhhhh     hhhhhhh  aaaaaaaaaa  aaaa
                          p:::::p
                          p:::::p
                         p:::::::p
                         p:::::::p
                         p:::::::p
                         ppppppppp`},
		{`[19  ]__[9 o]__
[14  ]o[21 O]o
[10  ]o[29 O]o
[7  ]o[35 O]o
[5  ]o[39 O]o
[3  ]o[43 O]o
  o[11 O]*  *[14 O]*  *[12 O]o
 o[11 O][6  ][12 O][6  ][12 O]o
 o[12 O]o  o[14 O]o  o[13 O]o
o[49 O]o
o[4 O][5  ][31 O][5  ][4 O]o
o[6 O] [35 O] [6 O]o
 *[5 O]  [33 O]  [5 O]*
 *[6 O]  *[29 O]*  [6 O]*
  *[6 O]  *[27 O]*  [6 O]*
[5  ]*[6 O]o  *[23 O]*  o[6 O]*
[5  ]*[7 O]o  *[17 O]*  o[7 O]*
[7  ]*[8 O]o  *[11 O]*  o[8 O]*
[10  ]*[8 O]o[11  ]o[8 O]*
[14  ]*[21 O]*
[19  ]""[9 o]""`,
			`                   __ooooooooo__
              oOOOOOOOOOOOOOOOOOOOOOo
          oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
       oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
     oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
   oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
  oOOOOOOOOOOO*  *OOOOOOOOOOOOOO*  *OOOOOOOOOOOOo
 oOOOOOOOOOOO      OOOOOOOOOOOO      OOOOOOOOOOOOo
 oOOOOOOOOOOOOo  oOOOOOOOOOOOOOOo  oOOOOOOOOOOOOOo
oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
oOOOO     OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO     OOOOo
oOOOOOO OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO OOOOOOo
 *OOOOO  OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO  OOOOO*
 *OOOOOO  *OOOOOOOOOOOOOOOOOOOOOOOOOOOOO*  OOOOOO*
  *OOOOOO  *OOOOOOOOOOOOOOOOOOOOOOOOOOO*  OOOOOO*
     *OOOOOOo  *OOOOOOOOOOOOOOOOOOOOOOO*  oOOOOOO*
     *OOOOOOOo  *OOOOOOOOOOOOOOOOO*  oOOOOOOO*
       *OOOOOOOOo  *OOOOOOOOOOO*  oOOOOOOOO*
          *OOOOOOOOo           oOOOOOOOO*
              *OOOOOOOOOOOOOOOOOOOOO*
                   ""ooooooooo""`},
	}

	for _, c := range cases {
		got, code := Decode(c.input)

		if code != 0 || got != c.want {
			t.Errorf("Decode(%q) = (%q, %d), want (%q, 0)",
				c.input, got, code, c.want)
		}
	}
}

// TestEncode verifies the compression of repeated characters.
func TestEncode(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"a", "a"},
		{"aaaaa", "aaaaa"},
		{"aaaaaa", "[6 a]"},
		{"######", "[6 #]"},
		{"aaaaaabbb", "[6 a]bbb"},
		{"èèè", "èèè"},
		{"èèèèèè", "[6 è]"},
		{"aaaaaabbbbbb", "[6 a][6 b]"},
		{"ABC", "ABC"},
		{"aaaaaaaaaa", "[10 a]"},
		{"      ", "[6  ]"},
		{"aaaaaa\nbbbbbb", "[6 a]\n[6 b]"},
	}

	for _, c := range cases {
		got, code := Encode(c.input)

		if code != 0 || got != c.want {
			t.Errorf("Encode(%q) = (%q, %d), want (%q, 0)",
				c.input, got, code, c.want)
		}
	}
}
