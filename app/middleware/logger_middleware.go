package middleware

import (
	"bytes"
	"io"
	"log"
	"time"

	"boilerplate-go-rest/app/helpers"

	"github.com/gin-gonic/gin"
)

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// LoggerMiddleware logs HTTP request details
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Read Request Body
		var reqBodyBytes []byte
		if c.Request.Body != nil {
			reqBodyBytes, _ = io.ReadAll(c.Request.Body)
			// Restore the io.ReadCloser to its original state
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBodyBytes))
		}

		// Intercept Response Body
		w := &responseBodyWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = w

		// Process request
		c.Next()

		// Log request details
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Printf("[%s] %s %s | Status: %d | Latency: %v | IP: %s",
			time.Now().Format("2006-01-02 15:04:05"),
			method,
			path,
			statusCode,
			latency,
			clientIP,
		)

		reqBodyStr := string(reqBodyBytes)
		resBodyStr := w.body.String()

		// Capture request headers
		reqHeaders := make(map[string]string)
		for key, values := range c.Request.Header {
			reqHeaders[key] = values[0]
		}

		env := helpers.GetEnv("APP_ENV", "development")
		logData := map[string]interface{}{
			"@timestamp":  time.Now().Format(time.RFC3339),
			"method":      method,
			"path":        path,
			"statusCode":  statusCode,
			"latency_ms":  latency.Milliseconds(),
			"client_ip":   clientIP,
			"req_headers": reqHeaders,
			"req_body":    reqBodyStr,
			"res_body":    resBodyStr,
			"app":         helpers.GetEnv("APP_NAME", "go-api-boilerplate"),
			"env":         env,
			"type":        "http_request",
		}

		// Send log to ElasticSearch asynchronously
		go helpers.SendToElastic(logData)
	}
}
