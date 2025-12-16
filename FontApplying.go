package main

import (
	"os"
	"strings"
)

func ApplyingFont(ou string) string {
	fn, err := os.ReadFile("fonts/standard.txt")
	if err != nil {
		return ""
	}
	if strings.ReplaceAll(ou, "\\n", "") == "" {
		ou = ou[2:]
	}

	lines := strings.Split(string(fn), "\n")
	f := make(map[rune][]string)
	for i := 32; i < 127; i++ {
		start := (i - 32) * 9
		char := rune(i) // rune i= rune(32 + (i - 32))
		rows := lines[start : start+8]
		if char == ' ' {
			maxLen := 0
			for _, row := range rows {
				if len(row) > maxLen {
					maxLen = len(row) //the length of the longest row
				}
			}
			// 2 have the same length
			for j := range rows {
				for len(rows[j]) < maxLen {
					rows[j] += " " // if this row has a length< the longest row : keep adding spaces until u reache it
				}
			}
		}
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
