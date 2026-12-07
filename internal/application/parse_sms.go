package application

import "github.com/ori-pyro/homework-4/internal/domain"

type ParseSMS struct {
	parse   domain.Parser
	journal domain.Journal
	metrics domain.Metrics
}

func NewParseSMS(parse domain.Parser, journal domain.Journal, metrics domain.Metrics) ParseSMS {
	return ParseSMS{parse: parse, journal: journal, metrics: metrics}
}

func (p ParseSMS) Execute(id, text string) (domain.Result, error) {
	if id == "" {
		return domain.Result{}, domain.InputError("Поле id обязательно")
	}

	result, err := p.parse(text)
	if err != nil {
		return domain.Result{}, err
	}

	if err := p.journal.Record(id, result.Status); err != nil {
		return domain.Result{}, err
	}
	if result.Status == domain.StatusManualReview {
		p.metrics.RecordManualReview()
	}
	return result, nil
}
