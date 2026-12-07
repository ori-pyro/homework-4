package outbound

import "github.com/ori-pyro/homework-4/internal/domain"

// ParseByRules проверяет текст перед разбором.
func ParseByRules(text string) (domain.Result, error) {
	if err := domain.ValidateText(text); err != nil {
		return domain.Result{}, err
	}
	return domain.Analyze(text), nil
}
