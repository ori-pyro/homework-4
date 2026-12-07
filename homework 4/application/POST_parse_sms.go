package application

import "smsparser/domain"

// ParseSMS связывает парсер и журнал для обработки SMS
type ParseSMS struct {
	parse domain.Parser
	logs  domain.LogStorage
}

func NewParseSMS(parse domain.Parser, logs domain.LogStorage) ParseSMS {
	return ParseSMS{parse: parse, logs: logs}
}

func (p ParseSMS) Record(entry domain.LogEntry) error {
	return p.logs.Record(entry)
}

func (p ParseSMS) Execute(id, text string) (domain.Result, error) {
	if id == "" {
		return domain.Result{}, domain.InputError("Поле id обязательно")
	}

	return p.parse(text)
}
