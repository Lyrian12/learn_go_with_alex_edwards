package main

import (
	"gojourney/internal/assert"
	"testing"
	"time"
)

func TestHumanDate(t *testing.T) {
	test := []struct {
		name string
		tm   time.Time
		want string
	}{
		{
			name: "UTC",
			tm:   time.Date(2026, 12, 1, 0, 20, 0, 0, time.UTC),
			want: "1 Dec 2026 at 00:20",
		},
		{
			name: "Empty",
			tm:   time.Time{},
			want: "",
		},
		{
			name: "CET",
			tm:   time.Date(2026, 12, 1, 1, 20, 0, 0, time.FixedZone("CET", 3600)),
			want: "1 Dec 2026 at 00:20",
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			hd := humanDate(tt.tm)
			assert.Equal(t, hd, tt.want)
		})
	}

}
