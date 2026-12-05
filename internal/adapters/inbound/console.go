package inbound

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"io"

	"github.com/ori-pyro/homework-4/internal/domain"
)

const smsIDBytes = 16

func RunConsole(input io.Reader, output io.Writer, execute func(id, text string) (domain.Result, error)) error {
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		// Каждой строке даём свой ID.
		var id [smsIDBytes]byte
		if _, err := rand.Read(id[:]); err != nil {
			return fmt.Errorf("создание ID SMS: %w", err)
		}
		result, validationErr := execute(fmt.Sprintf("console-%x", id[:]), scanner.Text())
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
