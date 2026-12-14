package main

import "strings"

func cleanInput(text string) []string  {
	text    = strings.Trim(text, " ")
	words  := strings.Split(text, " ")

	output := []string{}
	for _, word := range words {
		word = strings.Trim(word, " ")
		if word == "" {
			continue
		}
		output = append(output, strings.ToLower(word))
	}

	return output
}