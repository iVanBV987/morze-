package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	if Morse(input) {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}

func Morse(input string) bool {
	for _, r := range input {
		switch r {
		case '.', '-', '/', ' ', '\n', '\t', '\r':
		default:
			return false
		}
	}
	return true
}
