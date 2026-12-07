package outbound

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

type JournalEntry struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type RemoteJournal struct {
	endpoint string
	client   *http.Client
}

func NewRemoteJournal(endpoint, caFile string, timeout time.Duration) (*RemoteJournal, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("LOG_URL должен быть адресом HTTPS")
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("в файле %s нет сертификата", caFile)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	client := &http.Client{Timeout: timeout, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &RemoteJournal{endpoint, client}, nil
}

func (j *RemoteJournal) Record(id, status string) error {
	data, err := json.Marshal(JournalEntry{id, status})
	if err != nil {
		return err
	}
	resp, err := j.client.Post(j.endpoint, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("хранилище журнала вернуло %s", resp.Status)
	}
	return nil
}
