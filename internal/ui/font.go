// Package ui draws the control panel at the same pixel size as the scene.
package ui

import "github.com/aable0/willow/internal/art"

// Glyphs are 3x5, one digit per row, bits left to right (4, 2, 1).
var glyphs = map[rune]string{
	'A': "25755", 'B': "65656", 'C': "34443", 'D': "65556", 'E': "74647", 'F': "74644",
	'G': "34553", 'H': "55755", 'I': "72227", 'J': "11152", 'K': "55655", 'L': "44447",
	'M': "57755", 'N': "65555", 'O': "25552", 'P': "65644", 'Q': "25563", 'R': "65655",
	'S': "34216", 'T': "72222", 'U': "55557", 'V': "55552", 'W': "55775", 'X': "55255",
	'Y': "55222", 'Z': "71247",
	'0': "75557", '1': "26227", '2': "61247", '3': "61216", '4': "55711", '5': "74616",
	'6': "34757", '7': "71222", '8': "75757", '9': "75716",
	':': "02020", '-': "00700", '+': "02720", '.': "00002", ',': "00024", '\'': "22000", '%': "51245", '/': "11244",
	'<': "12421", '>': "42124", '=': "07070", '!': "22202", '~': "03600",
}

// Text draws s and returns the x after it.
func Text(c *art.Canvas, x, y int, s string, col art.Color) int {
	for _, r := range s {
		if g, ok := glyphs[r]; ok {
			for row := 0; row < 5; row++ {
				bits := g[row] - '0'
				for i := 0; i < 3; i++ {
					if bits&(4>>i) != 0 {
						c.Set(x+i, y+row, col)
					}
				}
			}
		}
		x += 4
	}
	return x
}

func textWidth(s string) int { return len([]rune(s))*4 - 1 }
