package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type apiClient struct {
	baseURL string
	key     string
	http    *http.Client
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func (c *apiClient) request(method, path string, body any, idempotencyKey string, out any) error {
	payload := ""
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = string(encoded)
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(method, strings.TrimRight(c.baseURL, "/")+path, strings.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			wait := time.Duration(1<<attempt) * 200 * time.Millisecond
			if seconds, parseErr := strconv.Atoi(resp.Header.Get("Retry-After")); parseErr == nil && seconds > 0 {
				wait = time.Duration(seconds) * time.Second
			}
			time.Sleep(wait)
			continue
		}
		var result envelope
		if err := json.Unmarshal(data, &result); err != nil {
			return fmt.Errorf("http %d: invalid response", resp.StatusCode)
		}
		if !result.OK {
			return fmt.Errorf("infrai request failed: %s", result.Error)
		}
		if out != nil && len(result.Data) > 0 {
			return json.Unmarshal(result.Data, out)
		}
		return nil
	}
	return fmt.Errorf("request retry budget exhausted")
}

func (c *apiClient) createCron(expr, task, key string) (string, error) {
	var data struct {
		JobID string `json:"job_id"`
	}
	err := c.request(http.MethodPost, "/v1/cron/create", map[string]string{"cron_expr": expr, "task": task}, key, &data)
	return data.JobID, err
}

func (c *apiClient) publish(payload string, key string) error {
	return c.request(http.MethodPost, "/v1/queue/publish", map[string]string{"payload": payload}, key, nil)
}

func (c *apiClient) consume(maxMessages int, visibilityTimeout int, key string) ([]queueMessage, error) {
	var data struct {
		Items []queueMessage `json:"items"`
	}
	err := c.request(http.MethodPost, "/v1/queue/consume", map[string]int{"max_messages": maxMessages, "visibility_timeout": visibilityTimeout}, key, &data)
	return data.Items, err
}

func (c *apiClient) ack(messageID, key string) error {
	return c.request(http.MethodPost, "/v1/queue/ack", map[string]string{"message_id": messageID}, key, nil)
}

type queueMessage struct {
	MessageID string `json:"message_id"`
	Payload   string `json:"payload"`
}
