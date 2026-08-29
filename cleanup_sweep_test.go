package main

import (
	"testing"
	"time"
)

func TestStaleCreatorRecordNeedsProcessing(t *testing.T) {
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	record := creatorRecord{ID: "creator-42", LastDelivery: now.Add(-25 * time.Hour), ContentReady: false}
	if !stale(record, now, 24*time.Hour) {
		t.Fatal("stale record should be queued")
	}
	record.ContentReady = true
	if stale(record, now, 24*time.Hour) {
		t.Fatal("ready content should remain untouched")
	}
}
