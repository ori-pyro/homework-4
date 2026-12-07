package application

import "smsparser/domain"

type GetLogs struct {
	logs domain.LogStorage
}

func NewGetLogs(logs domain.LogStorage) GetLogs {
	return GetLogs{logs: logs}
}

func (g GetLogs) Execute(id string) (string, bool, error) {
	return g.logs.FindStatus(id)
}
