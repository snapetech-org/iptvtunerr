package sports

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestKickoffRevisionAcrossDatesAndRestarts(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	old := now.Truncate(24 * time.Hour).Add(23 * time.Hour)
	newStart := old.Add(2 * time.Hour)
	file := filepath.Join(t.TempDir(), "schedule.json")
	s := NewService("", file)
	bucket := func(when time.Time, offset int) cacheEntry {
		return cacheEntry{Dataset: "nfl", Date: when.Format("2006-01-02"), FetchedAt: now.Add(time.Duration(offset) * time.Minute), Events: []Event{{ID: "nfl:42", Dataset: "nfl", StartsAt: when}}}
	}
	check := func(start time.Time, previous time.Time) Event {
		t.Helper()
		rows := s.CachedWindow([]string{"nfl"}, old.Add(-time.Hour), newStart.Add(time.Hour)).Events
		if len(rows) != 1 || !rows[0].StartsAt.Equal(start) || rows[0].PreviousStart == nil || !rows[0].PreviousStart.Equal(previous) || rows[0].RescheduledAt == nil {
			t.Fatalf("want one fixture moved from %v to %v, got %+v", previous, start, rows)
		}
		return rows[0]
	}
	if s.storeEntries([]cacheEntry{bucket(old, 0)}) {
		t.Fatal("first observation was a change")
	}
	// The old date may still be cached or have failed to refresh.
	if !s.storeEntries([]cacheEntry{bucket(newStart, 1)}) {
		t.Fatal("cross-date revision missed")
	}
	// A stale replay of yesterday's bucket alone must not undo the move.
	if s.storeEntries([]cacheEntry{bucket(old, 2)}) {
		t.Fatal("older date resurrected the retired kickoff")
	}
	row := check(newStart, old)
	*row.PreviousStart = time.Time{}
	if s.storeEntries([]cacheEntry{bucket(newStart, 2)}) {
		t.Fatal("unchanged refresh triggered a revision")
	}
	if !check(newStart, old).RescheduledAt.Equal(now.Add(time.Minute)) {
		t.Fatal("changed timestamp was reset")
	}
	s = NewService("", file)
	check(newStart, old)
	empty := bucket(newStart, 3)
	empty.Events = nil
	s.storeEntries([]cacheEntry{empty})
	if rows := s.CachedWindow([]string{"nfl"}, old, newStart).Events; len(rows) > 0 {
		t.Fatal("superseded game resurfaced")
	}
	s = NewService("", file)
	if !s.storeEntries([]cacheEntry{bucket(old, 4)}) {
		t.Fatal("lost revision while date was empty")
	}
	check(old, newStart)
	earlier := old.Add(-time.Hour)
	s.storeEntries([]cacheEntry{bucket(earlier, 5)})
	check(earlier, old)
}

func TestKickoffConflictingObservations(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	s := NewService("", "")
	initial := Event{ID: "nba:1", Dataset: "nba", StartsAt: now}
	moved := initial
	moved.StartsAt = now.Add(time.Hour)
	other := initial
	other.ID = "nba:2"
	update := func(rows ...Event) {
		s.storeEntries([]cacheEntry{{Dataset: "nba", Date: now.Format("2006-01-02"), FetchedAt: now, Events: rows}})
	}
	update(initial, other)
	update(initial, other, moved)
	events := s.CachedWindow([]string{"nba"}, now, now.Add(time.Hour)).Events
	if len(events) != 2 || events[0].ScheduleConflict || !events[1].ScheduleConflict {
		t.Fatalf("conflict not isolated to moved fixture: %+v", events)
	}
	update(moved)
	events = s.CachedWindow([]string{"nba"}, now, now.Add(time.Hour)).Events
	if len(events) != 1 || events[0].ScheduleConflict || events[0].PreviousStart == nil || !events[0].PreviousStart.Equal(now) {
		t.Fatalf("conflict not resolved: %+v", events)
	}
}

func TestKickoffLegacyCacheChoosesNewestObservationBeforeFiltering(t *testing.T) {
	now := time.Now().UTC()
	old := now.Truncate(24 * time.Hour).Add(23 * time.Hour)
	newStart := old.Add(50 * time.Hour)
	path := filepath.Join(t.TempDir(), "cache.json")
	var state diskState
	state.Version = 1
	for i, start := range []time.Time{newStart, old} {
		state.Entries = append(state.Entries, cacheEntry{Dataset: "mlb", Date: start.Format("2006-01-02"), FetchedAt: now.Add(-time.Duration(i) * time.Hour), Events: []Event{{ID: "mlb:88", Dataset: "mlb", StartsAt: start}}})
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	s := NewService("", path)
	if got := s.CachedWindow([]string{"mlb"}, old, old.Add(time.Hour)); len(got.Events) != 0 {
		t.Fatal("stale fixture escaped the revised window")
	}
	if got := s.CachedWindow([]string{"mlb"}, old, newStart); len(got.Events) != 1 || got.Events[0].PreviousStart == nil || !got.Events[0].StartsAt.Equal(newStart) {
		t.Fatalf("legacy cache %#v", got.Events)
	}
}

func TestKickoffRefreshFailurePreservesConfirmedHistory(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	day := now.Truncate(24 * time.Hour)
	s := NewService("test", "")
	response := ""
	s.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response)), Request: r}, nil
	})}
	refresh := func() (Snapshot, error) {
		s.nextRequest = time.Time{}
		return s.RefreshWindow(context.Background(), []string{"nba"}, day, day.Add(23*time.Hour), true)
	}
	for i := 0; i < 2; i++ {
		start := day.Add(time.Duration(16+i) * time.Hour)
		response = `{"response":[{"id":1,"league":"standard","date":{"start":"` + start.Format(time.RFC3339) + `"},"teams":{"visitors":{"name":"West City"},"home":{"name":"East City"}}}]}`
		snap, err := refresh()
		if err != nil || len(snap.Events) != 1 || snap.KickoffChanged != (i == 1) {
			t.Fatalf("refresh %d: %+v, %v", i, snap, err)
		}
	}
	for _, response = range []string{`{"errors":["offline"]}`, `{"response":null}`, `{}`} {
		snap, err := refresh()
		if err == nil || snap.KickoffChanged || len(snap.Events) != 1 || snap.Events[0].PreviousStart == nil {
			t.Fatalf("failed fetch lost revision: %+v, %v", snap, err)
		}
	}
}
