package outbound

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"smsparser/domain"
)

const (
	fullCardLength   = 16
	cardSuffixLength = 4
)

var (
	smsTokenRegex = regexp.MustCompile(`[\p{L}\p{N}_]+|[^\s\p{Z}]`)
	cardWordRegex = regexp.MustCompile(`^карт(а|ы|е|у|ой|ою|ам|ами|ах)?$`)
	digitsRegex   = regexp.MustCompile(`^[0-9]+$`)
)

// NewParser возвращает функцию разбора с заданным лимитом текста
func NewParser(maxTextLength int) domain.Parser {
	return func(text string) (domain.Result, error) {
		if err := validateText(text, maxTextLength); err != nil {
			return domain.Result{}, err
		}
		return analyze(text), nil
	}
}

func validateText(text string, maxTextLength int) error {
	if strings.TrimSpace(text) == "" {
		return domain.InputError("Поле text должно содержать текст SMS")
	}
	// Лимит применяется к числу символов
	if utf8.RuneCountInString(text) > maxTextLength {
		return domain.InputError(fmt.Sprintf("Поле text должно содержать не более %d символов", maxTextLength))
	}
	return nil
}

func analyze(text string) domain.Result {
	r := domain.Result{Status: domain.StatusManualReview}

	lower := strings.ToLower(text)
	hasBlock := strings.Contains(lower, "заблоки")
	hasUnblock := strings.Contains(lower, "разблоки")
	switch {
	case hasBlock && hasUnblock:
		// Две операции требуют ручного разбора
		r.Reason = "Указаны блокировка и разблокировка"
		return r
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
		return r
	}
	if r.Type == "unknown" {
		r.Reason = "Не определён тип операции"
		return r
	}

	r.Last4 = last4
	r.Status = domain.StatusParsed
	return r
}

func extractCardSuffix(text string) (string, string) {
	var cardNumber string
	var inCardContext bool
	for _, token := range smsTokenRegex.FindAllString(text, -1) {
		switch {
		case cardWordRegex.MatchString(token):
			// Слово «карта» позволяет принять четыре цифры номера
			inCardContext = true
		case inCardContext && (token == "№" || token == ":" || token == "*" || token == "или"):
			continue
		case (len(token) == fullCardLength || inCardContext && len(token) == cardSuffixLength) && digitsRegex.MatchString(token):
			// Разные номера требуют ручного разбора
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
