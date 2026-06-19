package main

import (
	"regexp"
	"strconv"
	"strings"
)

func HexToDecimal(hex string) string {
	words := ""
	word := strings.Fields(hex)
	for i := 0; i < len(word); i++ {
		if word[i] == "(hex)" && i > 0 {
			decimal, _ := strconv.ParseInt(word[i-1], 16, 64)
			word[i-1] = strconv.FormatInt(decimal, 10)
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(hex)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func BinToDecimal(bin string) string {
	words := ""
	word := strings.Fields(bin)
	for i := 0; i < len(word); i++ {
		if word[i] == "(bin)" && i > 0 {
			decimal, _ := strconv.ParseInt(word[i-1], 2, 64)
			word[i-1] = strconv.FormatInt(decimal, 10)
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(bin)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func ToUpper(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(up)" && i > 0 {
			word[i-1] = strings.ToUpper(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(up)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func ToLower(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(low)" && i > 0 {
			word[i-1] = strings.ToLower(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(low)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func CapitalizeFirstletter(s string) string {
	words := ""
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap)" && i > 0 {
			word[i-1] = strings.Title(word[i-1])
		}
	}
	for i := 0; i < len(word); i++ {
		if word[i] == "(cap)" {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func LastWordUp(s string) string {
	wordss := ""
	words := ""
	s = strings.ReplaceAll(s, "(low, ", "(low,")
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(low,") {
			for _, r := range word[i] {
				if r >= '0' && r <= '9' {
					wordss += string(r)
				}
			}
		}
		a, _ := strconv.Atoi(wordss)
		j := i - 1
		if a > j+1 {
			a = j + 1
		}
		for j = i - a; j <= i-1; j++ {
			word[j] = strings.ToLower(word[j])
		}
	}
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(low,") {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func LastWordLow(s string) string {
	wordss := ""
	words := ""
	s = strings.ReplaceAll(s, "(up, ", "(up,")
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(up,") {
			for _, r := range word[i] {
				if r >= '0' && r <= '9' {
					wordss += string(r)
				}
			}
		}
		a, _ := strconv.Atoi(wordss)
		j := i - 1
		if a > j+1 {
			a = j + 1
		}
		for j = i - a; j <= i-1; j++ {
			word[j] = strings.ToUpper(word[j])
		}
	}
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(up,") {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func LastWordCap(s string) string {
	wordss := ""
	words := ""
	s = strings.ReplaceAll(s, "(cap, ", "(cap,")
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(cap,") {
			for _, r := range word[i] {
				if r >= '0' && r <= '9' {
					wordss += string(r)
				}
			}
			a, _ := strconv.Atoi(wordss)
			j := i - 1
			if a > j+1 {
				a = j + 1
			}
			for j = i - a; j <= i-1; j++ {
				word[j] = strings.ToLower(word[j])
				word[j] = strings.Title(word[j])
			}
		}
	}
	for i := 0; i < len(word); i++ {
		if strings.Contains(word[i], "(cap,") {
			words += ""
		} else {
			words += word[i] + " "
		}
	}
	return strings.TrimSpace(words)
}

func FixPunctuation(s string) string {
	reRemoveSpace := regexp.MustCompile(`\s+([.,!?;:])`)
	reAddSpace := regexp.MustCompile(`([.,!?;:])([^\s.,!?;:])`)

	s = reRemoveSpace.ReplaceAllString(s, "$1")

	s = reAddSpace.ReplaceAllString(s, "$1 $2")

	return s
}

func FixSingleQuotes(text string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return re.ReplaceAllString(text, "'$1'")
}

func FixAandAn(s string) string {
	re := regexp.MustCompile(`\b([Aa])\s+([aeiouhAEIOUH]\w*)`)
	return re.ReplaceAllStringFunc(s, func(s string) string {
		articles := strings.Fields(s)

		if articles[0] == "A" {
			return "An " + articles[1]
		}
		return "an " + articles[1]
	})
}
