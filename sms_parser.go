package main

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	fullCardLength   = 16
	cardSuffixLength = 4
)

var (
	phoneRegex    = regexp.MustCompile(`\+?\d{11}`)
	smsTokenRegex = regexp.MustCompile(`[\p{L}\p{N}_]+|[^\s\p{Z}]`)
	cardWordRegex = regexp.MustCompile(`^карт(а|ы|е|у|ой|ою|ам|ами|ах)?$`)
	digitsRegex   = regexp.MustCompile(`^[0-9]+$`)
)

type Request struct {
	Text string
}

type Result struct {
	Last4  string
	Phone  string
	Type   string
	Status string
	Reason string
}

func parse(req Request) Result {
	r := Result{Status: "manual_review"}
	if m := phoneRegex.FindString(req.Text); m != "" {
		r.Phone = m
	}

	lower := strings.ToLower(req.Text)
	if strings.Contains(lower, "заблоки") {
		r.Type = "block"
	} else if strings.Contains(lower, "разблоки") {
		r.Type = "unblock"
	} else {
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
	r.Status = "parsed"
	return r
}

func extractCardSuffix(text string) (string, string) {
	var cardNumber string
	var inCardContext bool
	for _, token := range smsTokenRegex.FindAllString(text, -1) {
		switch {
		case cardWordRegex.MatchString(token):
			inCardContext = true
		case inCardContext && (token == "№" || token == ":" || token == "*" || token == "или"):
			continue
		case (len(token) == fullCardLength || inCardContext && len(token) == cardSuffixLength) && digitsRegex.MatchString(token):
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
	for {
		var text string
		fmt.Scanln(&text)
		res := parse(Request{Text: text})
		fmt.Printf("%+v\n", res)
	}
}
