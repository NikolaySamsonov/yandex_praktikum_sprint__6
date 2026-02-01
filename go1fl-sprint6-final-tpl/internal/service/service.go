package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")

func ConvertAuto(input string) (string, error) {
	s := input
	if s == "" {
		return "", ErrEmptyInput
	}

	if looksLikeMorse(s) {

		return morse.ToText(s), nil
	}

	return morse.ToMorse(s), nil
}

func looksLikeMorse(s string) bool {
	for _, r := range s {
		switch r {
		case '.', '-', '/', ' ', '\n', '\r', '\t':

		default:
			return false
		}
	}
	return true
}
