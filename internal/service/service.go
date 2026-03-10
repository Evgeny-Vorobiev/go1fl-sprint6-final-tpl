package service

import (
	"fmt"
	"strings"

	"github.com/Evgeny-Vorobiev/go1fl-sprint6-final-tpl/pkg/morse"
)

// IsMorse проверяет, содержит ли строка только символы кода Морзе
func IsMorse(s string) bool {
	allowed := ".- /"
	for _, char := range s {
		if !strings.ContainsRune(allowed, char) {
			return false
		}
	}
	return true
}

// Convert обрабатывает строку: если это Морзе — конвертирует в текст, если текст — в Морзе
func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}

	if IsMorse(input) {
		result := morse.ToText(input)
		if result == "" && input != "" {
			return "", fmt.Errorf("failed to convert morse code to text")
		}
		return result, nil
	} else {
		result := morse.ToMorse(input)
		if result == "" && input != "" {
			return "", fmt.Errorf("failed to convert text to morse code")
		}
		return result, nil
	}
}
