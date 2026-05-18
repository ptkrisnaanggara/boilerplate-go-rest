package helpers

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// SendToElastic sends arbitrary JSON payload to ElasticSearch asynchronously
func SendToElastic(logData map[string]interface{}) {
	node := os.Getenv("ELASTICSEARCH_NODE")
	if node == "" {
		return // ElasticSearch not configured
	}

	username := os.Getenv("ELASTICSEARCH_USERNAME")
	password := os.Getenv("ELASTICSEARCH_PASSWORD")
	index := os.Getenv("ELASTICSEARCH_INDEX")
	if index == "" {
		env := os.Getenv("APP_ENV")
		appName := os.Getenv("APP_NAME")
		if appName == "" {
			appName = "go-api-boilerplate"
		}
		if env == "" {
			env = "development"
		}
		index = appName + "-logs-" + env
	}

	bodyBytes, err := json.Marshal(logData)
	if err != nil {
		return
	}

	url := node + "/" + index + "/_doc"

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
	if clientErr != nil {
		slog.Debug("Failed to send log to ElasticSearch", slog.String("error", clientErr.Error()))
		return
	}
	defer resp.Body.Close()
}
