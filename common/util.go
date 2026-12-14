package common

import (
	"errors"
	"fmt"
	"hash/fnv"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/rivo/tview"
)

var Application *tview.Application = nil

func InitApplication() {
	Application = tview.NewApplication()
}

// HashTwoStrings returns a stable 64-bit hash derived from s1 and s2.
// A zero byte is used as an explicit separator to avoid collisions
// when strings could concatenate in ambiguous ways.
func HashTwoStrings(s1, s2 string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s1))
	_, _ = h.Write([]byte{0}) // separator
	_, _ = h.Write([]byte(s2))
	return h.Sum64()
}

// Returns true if the string contains any whitespace (space, tab, newline, etc).
func ContainsSpace(s string) bool {
	for _, r := range s {
		if unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

// ASCII-based special character check: true if any char is not A-Z, a-z or 0-9.
var nonAlnumASCII = regexp.MustCompile(`[^A-Za-z0-9-_]`)

func ContainsSpecialASCII(s string) bool {
	return nonAlnumASCII.MatchString(s)
}

func MinOfInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func FindNextAvailableName(names []string, nameFrom string, suffix string) (string, error) {
	if len(strings.TrimSpace(nameFrom)) == 0 {
		return "", errors.New("name from is empty")
	}
	if len(names) == 0 {
		return "", errors.New("names array is empty")
	}
	if suffix == "" {
		return "", errors.New("Suffix is empty")
	}
	if !strings.Contains(suffix, "%d") {
		return "", errors.New("Suffix does not contain %d formatter")
	}
	var suffixStripped = strings.Split(suffix, "%d")[0]
	var nameStripped = strings.Split(nameFrom, suffixStripped)[0]
	var namesFiltered = []string{}
	for _, name := range names {
		if strings.HasPrefix(name, nameStripped) {
			namesFiltered = append(namesFiltered, name)
		}
	}
	sort.Strings(namesFiltered)
	var nameNext string
	var count = 0
	if len(namesFiltered) > 0 {
		lastMatchedHost := namesFiltered[len(namesFiltered)-1]
		splitStr := strings.Split(lastMatchedHost, suffixStripped)
		var err error
		if len(splitStr) > 1 {
			count, err = strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(splitStr[1], ")")))
			if err != nil {
				count = 0
			} else {
				count = count + 1
			}
		}
	}
	nameNext = nameStripped + fmt.Sprintf(suffix, count)
	return nameNext, nil
}
