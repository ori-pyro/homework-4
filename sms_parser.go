package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	fullCardLength   = 16
	cardSuffixLength = 4
	maxSMSTextLength = 1000
)

var (
	smsTokenRegex = regexp.MustCompile(`[\p{L}\p{N}_]+|[^\s\p{Z}]`)
	cardWordRegex = regexp.MustCompile(`^карт(а|ы|е|у|ой|ою|ам|ами|ах)?$`)
	digitsRegex   = regexp.MustCompile(`^[0-9]+$`)
)

type Request struct {
	Text string
}

type Result struct {
	Last4  string
	Type   string
	Status string
	Reason string
}

func validateSMSText(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("Поле text должно содержать текст SMS")
	}
	// Считаем длину SMS в символах.
	if utf8.RuneCountInString(text) > maxSMSTextLength {
		return fmt.Errorf("Поле text должно содержать не более %d символов", maxSMSTextLength)
	}
	return nil
}

func parse(req Request) (Result, error) {
	if err := validateSMSText(req.Text); err != nil {
		return Result{}, err
	}

	r := Result{Status: "manual_review"}

	lower := strings.ToLower(req.Text)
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
	r.Status = "parsed"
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

func main() {
	if err := runConsole(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runConsole(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		result, validationErr := parse(Request{Text: scanner.Text()})
		var writeErr error
		// После ошибки ввода читаем следующее SMS.
		if validationErr != nil {
			_, writeErr = fmt.Fprintf(output, "Ошибка ввода: %v\n", validationErr)
		} else {
			_, writeErr = fmt.Fprintf(output, "%+v\n", result)
		}
		if writeErr != nil {
			return fmt.Errorf("запись результата: %w", writeErr)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("чтение SMS: %w", err)
	}
	return nil
}
