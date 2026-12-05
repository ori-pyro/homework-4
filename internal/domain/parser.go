package domain

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	fullCardLength   = 16
	cardSuffixLength = 4
	maxSMSTextLength = 1000
)

const (
	StatusParsed       = "parsed"
	StatusManualReview = "manual_review"
)

var (
	smsTokenRegex = regexp.MustCompile(`[\p{L}\p{N}_]+|[^\s\p{Z}]`)
	cardWordRegex = regexp.MustCompile(`^карт(а|ы|е|у|ой|ою|ам|ами|ах)?$`)
	digitsRegex   = regexp.MustCompile(`^[0-9]+$`)
)

type Result struct {
	Last4  string
	Type   string
	Status string
	Reason string
}

type InputError string

func (err InputError) Error() string {
	return string(err)
}

func validateSMSText(text string) error {
	if strings.TrimSpace(text) == "" {
		return InputError("Поле text должно содержать текст SMS")
	}
	// Считаем длину SMS в символах.
	if utf8.RuneCountInString(text) > maxSMSTextLength {
		return InputError(fmt.Sprintf("Поле text должно содержать не более %d символов", maxSMSTextLength))
	}
	return nil
}

// Parse проверяет текст и разбирает SMS.
func Parse(text string) (Result, error) {
	if err := validateSMSText(text); err != nil {
		return Result{}, err
	}

	r := Result{Status: StatusManualReview}

	lower := strings.ToLower(text)
	hasBlock := strings.Contains(lower, "заблоки")
	hasUnblock := strings.Contains(lower, "разблоки")
	switch {
	case hasBlock && hasUnblock:
		// При двух операциях оставляем выбор оператору.
		r.Reason = "Указаны блокировка и разблокировка"
		return r, nil
	case hasBlock:
		r.Type = "block"
	case hasUnblock:
		r.Type = "unblock"
	default:
		r.Type = "unknown"
	}

	last4, reason := extractCardSuffix(lower)
	if reason != "" {
		r.Reason = reason
		return r, nil
	}
	if r.Type == "unknown" {
		r.Reason = "Не определён тип операции"
		return r, nil
	}

	r.Last4 = last4
	r.Status = StatusParsed
	return r, nil
}

func extractCardSuffix(text string) (string, string) {
	var cardNumber string
	var inCardContext bool
	for _, token := range smsTokenRegex.FindAllString(text, -1) {
		switch {
		case cardWordRegex.MatchString(token):
			// После слова «карта» принимаем четыре цифры.
			inCardContext = true
		case inCardContext && (token == "№" || token == ":" || token == "*" || token == "или"):
			continue
		case (len(token) == fullCardLength || inCardContext && len(token) == cardSuffixLength) && digitsRegex.MatchString(token):
			// При двух разных номерах нужен ручной разбор.
			if cardNumber != "" && cardNumber != token {
				return "", "Указано несколько возможных карт"
			}
			cardNumber = token
			inCardContext = true
		default:
			inCardContext = false
		}
	}

	if cardNumber == "" {
		return "", "Не указан номер карты"
	}
	return cardNumber[len(cardNumber)-cardSuffixLength:], ""
}
