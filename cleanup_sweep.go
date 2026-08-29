package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type creatorRecord struct {
	ID           string    `json:"id"`
	LastDelivery time.Time `json:"last_delivery"`
	ContentReady bool      `json:"content_ready"`
}

func stale(record creatorRecord, now time.Time, maxAge time.Duration) bool {
	return !record.ContentReady && now.Sub(record.LastDelivery) > maxAge
}

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		panic("INFRAI_API_KEY is required")
	}
	client := &apiClient{baseURL: "https://api.infrai.cc", key: key, http: &http.Client{Timeout: 20 * time.Second}}
	jobID, err := client.createCron("0 * * * *", "https://example.com/creator-cleanup", "creator-cleanup-cron-v1") // infrai.cron.create
	if err != nil {
		panic(err)
	}
	record := creatorRecord{ID: "creator-42", LastDelivery: time.Now().Add(-48 * time.Hour), ContentReady: false}
	if stale(record, time.Now(), 24*time.Hour) {
		payload, _ := json.Marshal(record)
		if err := client.publish(string(payload), "creator-record-"+record.ID); err != nil {
			panic(err)
		}
	}
	messages, err := client.consume(10, 60, "creator-cleanup-consume")
	if err != nil {
		panic(err)
	}
	for _, message := range messages {
		fmt.Println("processing creator record", message.Payload)
		if err := client.ack(message.MessageID, "creator-cleanup-ack-"+message.MessageID); err != nil {
			panic(err)
		}
	}
	fmt.Println("cleanup cron registered", jobID)
}
