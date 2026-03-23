package fhir

import (
	"encoding/json"
	"testing"
)

func TestBuildServiceRequestOccurrenceTiming_fullDaily(t *testing.T) {
	other := "Custom note"
	tm := BuildServiceRequestOccurrenceTiming(
		"2025-03-20",
		CareFrequencyDaily,
		VisitTimeAfternoon,
		6,
		&other,
	)
	if tm == nil {
		t.Fatal("expected non-nil timing")
	}
	b, err := json.Marshal(tm)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"event":["2025-03-20"],"repeat":{"frequency":1,"period":"1","periodUnit":"d","when":["AFT"]},"code":{"text":"Custom note"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestBuildServiceRequestOccurrenceTiming_weeklyNoonCode5(t *testing.T) {
	tm := BuildServiceRequestOccurrenceTiming(
		"2025-01-01",
		CareFrequencyWeekly,
		VisitTimeNoon,
		5,
		nil,
	)
	b, err := json.Marshal(tm)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"event":["2025-01-01"],"repeat":{"frequency":1,"period":"1","periodUnit":"wk","when":["NOON"]},"code":{"text":"No preference was given"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestBuildServiceRequestOccurrenceTiming_otherFallback(t *testing.T) {
	tm := BuildServiceRequestOccurrenceTiming(
		"",
		CareFrequencyNone,
		0,
		6,
		nil,
	)
	b, err := json.Marshal(tm)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"code":{"text":"Other"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestBuildServiceRequestOccurrenceTiming_empty(t *testing.T) {
	if BuildServiceRequestOccurrenceTiming("", CareFrequencyNone, 0, 0, nil) != nil {
		t.Fatal("expected nil")
	}
}
