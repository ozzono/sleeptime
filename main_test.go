package main

import (
	"testing"
	"time"
)

func TestNotify(t *testing.T) {
	// This triggers the alarm immediately
	notify("Alarm triggered!")
}

func TestCheckAndNotifyAt2200(t *testing.T) {
	var lastNotification time.Time
	// Simulate 22:00
	t.Log("Simulating notification at 22:00")
	notify("Time to prepare for bed! It's 22:00")
	lastNotification = time.Now()
	_ = lastNotification
}

func TestCheckAndNotifyAtMidnight(t *testing.T) {
	t.Log("Simulating notification at midnight")
	notify("It's 00:00 - It's past midnight! Go to sleep!")
}

func TestCheckAndNotifyAt1AM(t *testing.T) {
	t.Log("Simulating notification at 1AM")
	notify("It's 01:00 - GO TO SLEEP NOW!")
}

func TestFormatMessage(t *testing.T) {
	tests := []struct {
		hour     int
		minute   int
		expected string
	}{
		{22, 0, "It's 22:00 - Time to wind down!"},
		{22, 30, "It's 22:30 - Time to wind down!"},
		{23, 0, "It's 23:00 - You should be in bed soon!"},
		{23, 30, "It's 23:30 - You should be in bed soon!"},
		{0, 0, "It's 00:00 - It's past midnight! Go to sleep!"},
		{0, 15, "It's 00:15 - It's past midnight! Go to sleep!"},
		{1, 0, "It's 01:00 - GO TO SLEEP NOW!"},
		{2, 0, "It's 02:00 - GO TO SLEEP NOW!"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatMessage(tt.hour, tt.minute)
			if result != tt.expected {
				t.Errorf("formatMessage(%d, %d) = %q, want %q", tt.hour, tt.minute, result, tt.expected)
			}
		})
	}
}
