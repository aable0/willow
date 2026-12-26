package sim

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand"
	"strconv"
	"strings"
)

const longestName = 16

var fold = strings.NewReplacer("Ç", "C", "Ğ", "G", "İ", "I", "Ö", "O", "Ş", "S", "Ü", "U",
	"Ä", "A", "Å", "A", "Â", "A", "Î", "I", "Û", "U", "É", "E", "È", "E", "Ñ", "N", "ẞ", "SS", "ß", "SS")

// SeedOf turns what somebody typed into a seed, and into the name it is shown
// with. A whole number is the seed itself. Anything else is a word; capitals
// and accents make no difference.
func SeedOf(text string) (seed int64, name string, err error) {
	name = fold.Replace(strings.ToUpper(strings.Join(strings.Fields(text), " ")))
	if name == "" {
		return 0, "", errors.New("a seed is a number or a word")
	}
	if n, err := strconv.ParseInt(name, 10, 64); err == nil && n != 0 && n < shaped {
		return n, strconv.FormatInt(n, 10), nil
	}
	if len(name) > longestName {
		return 0, "", fmt.Errorf("a seed has at most %d letters", longestName)
	}
	for _, c := range name {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ' ' || c == '-') {
			return 0, "", fmt.Errorf("a seed cannot contain %q", c)
		}
	}
	h := fnv.New64a()
	h.Write([]byte(name))
	return int64(h.Sum64()&(shaped-1) | shaped), name, nil
}

// NewName makes up a name for a new tree, easy to say and to type.
func NewName(r *rand.Rand) string {
	const first, vowels = "BDFGHKLMNPRSTVYZ", "AEIOU"
	name := make([]byte, 0, 7)
	for range 3 {
		name = append(name, first[r.Intn(len(first))], vowels[r.Intn(len(vowels))])
	}
	if r.Intn(2) == 0 {
		name = append(name, "KLMNRS"[r.Intn(6)])
	}
	return string(name)
}
