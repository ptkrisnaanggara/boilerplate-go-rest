package helpers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// ElasticLogWriter intercepts standard log output, writes to console, and sends to ElasticSearch.
type ElasticLogWriter struct {
	FallbackWriter *os.File
}

func (w *ElasticLogWriter) Write(p []byte) (n int, err error) {
	// 1. Write to the console (original destination)
	n, err = w.FallbackWriter.Write(p)

	// 2. Send to ElasticSearch asynchronously
	msg := string(p)
	go func() {
		env := GetEnv("APP_ENV", "development")
		logData := map[string]interface{}{
			"@timestamp": time.Now().Format(time.RFC3339),
			"message":    strings.TrimSpace(msg),
			"app":        GetEnv("APP_NAME", "go-api-boilerplate"),
			"env":        env,
			"type":       "app_log",
		}
		SendToElastic(logData)
	}()

	return n, err
}

// SendToElastic sends arbitrary JSON payload to ElasticSearch asynchronously
func SendToElastic(logData map[string]interface{}) {
	node := GetEnv("ELASTICSEARCH_NODE", "")
	if node == "" {
		return // ElasticSearch not configured
	}

	username := GetEnv("ELASTICSEARCH_USERNAME", "")
	password := GetEnv("ELASTICSEARCH_PASSWORD", "")
	env := GetEnv("APP_ENV", "development")
	appName := GetEnv("APP_NAME", "go-api-boilerplate")

	bodyBytes, err := json.Marshal(logData)
	if err != nil {
		return
	}

	indexName := appName + "-logs-" + env
	url := node + "/" + indexName + "/_doc"

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	if username != "" && password != "" {
		req.SetBasicAuth(username, password)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, clientErr := client.Do(req)
	if clientErr == nil {
		defer resp.Body.Close()
	}
}

// InitElasticLogger replaces the default log writer with ElasticLogWriter
func InitElasticLogger() {
	log.SetOutput(&ElasticLogWriter{FallbackWriter: os.Stdout})
}
