package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/pkg/morse"
)

func TextCoding(s string) (string, error) {
	if s == "" {
		return "", errors.New("empty string value")
	}

	if strings.Trim(s, ".- /\n\r\t") != "" {
		return morse.ToMorse(s), nil
	}
	return morse.ToText(s), nil
}
