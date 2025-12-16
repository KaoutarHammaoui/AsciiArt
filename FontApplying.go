package main

import (
	"os"
	"strings"
)

func ApplyingFont(ou string) string {
	fn, err := os.ReadFile("fonts/thinkertoy.txt")
	if err != nil {
		return ""
	}
	if strings.ReplaceAll(ou, "\\n", "") == "" { // "" {"",""}
		ou = ou[2:]
	}

	lines := strings.Split(string(fn), "\n")
	f := make(map[rune][]string)
	for i := 32; i < 127; i++ {
		start := (i - 32) * 9
		char := rune(i) // rune i= rune(32 + (i - 32))
		rows := lines[start : start+8]
		f[char] = rows
	}
	res := ""
	pe := strings.Split(ou, "\\n")

	for _, c := range pe {
		if c == "" {
			res += "\n"
			continue
		}
		for i := 0; i < 8; i++ {
			for _, b := range c {
				artC := f[b]
				res += artC[i]
			}
			res += "\n"
		}
	}
	return res
}
