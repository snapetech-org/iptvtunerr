package tuner

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/snapetech/iptvtunerr/internal/catalog"
	"github.com/snapetech/iptvtunerr/internal/sports"
)

func revisedGame() sports.Event {
	observed := time.Now().UTC().Truncate(time.Minute)
	old := observed.Add(time.Hour)
	return sports.Event{ID: "nfl:42", Dataset: "nfl", HomeTeam: "East City", AwayTeam: "West City", HomeTeamCode: "EST", AwayTeamCode: "WST", StartsAt: old.Add(2 * time.Hour), PreviousStart: &old, RescheduledAt: &observed}
}

func gameListing(start time.Time, title string) string {
	return fmt.Sprintf(`<programme channel="stadium" start="%s" stop="%s"><title>%s</title></programme>`, formatXMLTVTime(start), formatXMLTVTime(start.Add(3*time.Hour)), title)
}

func TestSportsRevisedMatching(t *testing.T) {
	game := revisedGame()
	playable := catalog.LiveChannel{ChannelID: "one", GuideName: "East City vs West City", StreamURL: "http://example.test/live"}
	candidate := sportsGuideMatch{channel: playable, program: xmlProgramme{Title: xmlValue{Value: "East City at West City"}}}
	for _, tc := range []struct {
		name              string
		offset, remaining time.Duration
		title             string
		want              bool
	}{
		{"stale overlapping listing", -2 * time.Hour, time.Hour, "East City vs West City", false},
		{"pregame", -time.Minute, time.Hour, "East City vs West City", false},
		{"channel alone", 0, time.Hour, "News", false},
		{"channel placeholder", 0, time.Hour, playable.GuideName, false},
		{"single team", 0, time.Hour, "East City", false},
		{"short tail", 0, 29 * time.Minute, "EST vs WST", false},
		{"implausible end", 0, 8 * time.Hour, "EST vs WST", false},
		{"codes", 0, 30 * time.Minute, "EST vs WST", true},
		{"rounded kickoff", 20 * time.Second, 3 * time.Hour, "East City at West City", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := candidate
			c.start, c.stop = game.StartsAt.Add(tc.offset), game.StartsAt.Add(tc.remaining)
			c.program.Title.Value = tc.title
			if got := matchSportsEventToGuide(game, []sportsGuideMatch{c}); (len(got) > 0) != tc.want {
				t.Fatalf("got %d matches", len(got))
			}
		})
	}
	candidate.start, candidate.stop = *game.PreviousStart, game.StartsAt.Add(time.Hour)
	game.PreviousStart, game.RescheduledAt = nil, nil
	if len(matchSportsEventToGuide(game, []sportsGuideMatch{candidate})) != 1 {
		t.Fatal("unchanged game lost ordinary three-hour matching")
	}
	candidate.alternative = true
	if len(matchSportsEventToGuide(game, []sportsGuideMatch{candidate})) != 0 {
		t.Fatal("alternate leaked into ordinary matching")
	}
}

func TestSportsRevisionFeedsRecoverWithoutReusingStaleStop(t *testing.T) {
	game := revisedGame()
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	settings := sports.DefaultAutomationSettings()
	settings.Enabled, settings.Datasets = true, []string{"nfl"}
	if _, err := sports.SaveAutomationSettings(settingsPath, settings); err != nil {
		t.Fatal(err)
	}
	cachePath := filepath.Join(dir, "schedule.json")
	cache := map[string]any{"version": 1, "entries": []any{map[string]any{"dataset": "nfl", "date": game.StartsAt.Format("2006-01-02"), "fetched_at": time.Now().UTC(), "events": []sports.Event{game}}}}
	data, err := json.Marshal(cache)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(cachePath, data, 0600); err != nil {
		t.Fatal(err)
	}
	ch := catalog.LiveChannel{ChannelID: "feed", GuideName: "Sports", GuideNumber: "8", TVGID: "stadium", StreamURL: "http://example.test/play"}
	s := &Server{Sports: sports.NewService("", cachePath), SportsAutomationFile: settingsPath, Channels: []catalog.LiveChannel{ch}, xmltv: &XMLTV{}}
	read := func(h http.Handler, path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("feed status %d, headers %v", w.Code, w.Header())
		}
		return w.Body.String()
	}
	stale := gameListing(*game.PreviousStart, "West City at East City")
	fresh := gameListing(game.StartsAt, "WST at EST")
	for _, data := range []string{"", "<tv><programme>", "<tv>" + stale + "</tv>"} {
		s.xmltv.cachedXML = []byte(data)
		report := s.sportsAutomationView().Report
		if report.GeneratedCount != 0 || report.UnmatchedEventCount != 1 || len(report.Events) != 1 || !report.Events[0].AwaitingGuide || report.Events[0].Reason == "" {
			t.Fatalf("pending report %+v", report)
		}
		if strings.Contains(read(s.serveSportsEventM3U(), "/sports/live.m3u"), "#EXTINF") || strings.Contains(read(s.serveSportsEventGuide(), "/sports/guide.xml"), "<programme") {
			t.Fatal("withheld game leaked to feeds")
		}
	}
	s.xmltv.cachedXML = []byte("<tv>" + stale + fresh + "</tv>")
	report := s.sportsAutomationView().Report
	if report.GeneratedCount != 1 || report.Events[0].AwaitingGuide || report.Channels[0].SourceProgramme != "WST at EST" {
		t.Fatalf("corrected report %+v", report)
	}
	feed := report.Channels[0]
	if !strings.Contains(read(s.serveSportsEventM3U(), "/sports/live.m3u"), "/stream/feed") {
		t.Fatal("no original stream")
	}
	var guide xmlTVRoot
	if err := xml.Unmarshal([]byte(read(s.serveSportsEventGuide(), "/sports/guide.xml")), &guide); err != nil || len(guide.Programmes) != 1 {
		t.Fatalf("guide %+v err %v", guide, err)
	}
	p := guide.Programmes[0]
	if p.Start != formatXMLTVTime(game.StartsAt) || p.Stop != formatXMLTVTime(game.StartsAt.Add(3*time.Hour)) || p.Channel != feed.ID {
		t.Fatalf("wrong event times or ID: %+v", p)
	}
	old := game
	old.StartsAt = *game.PreviousStart
	if generatedSportsChannel(old, sportsGuideMatch{channel: ch}).ID != feed.ID {
		t.Fatal("channel identity changed")
	}
	s.xmltv.cachedXML = []byte("<tv>" + stale + "</tv>")
	if s.sportsAutomationView().Report.GeneratedCount != 0 {
		t.Fatal("guide regression restored stale listing")
	}
}

func TestSportsCorrectionDoesNotChangeOrdinaryGuide(t *testing.T) {
	game := revisedGame()
	old := gameListing(*game.PreviousStart, "West City at East City")
	corrected := gameListing(game.StartsAt, "WST vs EST")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/xmltv.php" {
			fmt.Fprint(w, "<tv>"+old+"</tv>")
			return
		}
		fmt.Fprint(w, "<tv>"+corrected+"</tv>")
	}))
	defer upstream.Close()
	ch := catalog.LiveChannel{ChannelID: "feed", GuideName: "Sports", GuideNumber: "8", TVGID: "stadium", StreamURL: "http://example.test/play"}
	x := &XMLTV{Channels: []catalog.LiveChannel{ch}, SourceURL: upstream.URL + "/external", ProviderEPGEnabled: true, ProviderBaseURL: upstream.URL, ProviderUser: "u", ProviderPass: "p", Client: upstream.Client()}
	x.sportsRevisions = func() sportsRevisionIndex { return sportsRevisionIndex{game.StartsAt.Unix() / 60: {game}} }
	x.refresh()
	if !strings.Contains(string(x.cachedXML), "West City") || strings.Contains(string(x.cachedXML), "WST vs EST") {
		t.Fatalf("regular guide priority changed: %s", x.cachedXML)
	}
	s := &Server{Channels: x.Channels, xmltv: x}
	settings := sports.DefaultAutomationSettings()
	settings.Enabled, settings.Datasets = true, []string{"nfl"}
	report := func() SportsAutomationReport {
		return s.buildSportsAutomationReport(settings, sports.Snapshot{Events: []sports.Event{game}})
	}
	if got := report(); got.GeneratedCount != 1 || got.Channels[0].SourceProgramme != "WST vs EST" {
		t.Fatalf("missing external correction: %+v", got)
	}
	game.ScheduleConflict = true
	if got := report(); got.GeneratedCount != 0 || !strings.Contains(got.Events[0].Reason, "Conflicting") {
		t.Fatalf("scheduled conflict leaked: %+v", got)
	}
	game.ScheduleConflict = false
	for _, status := range []string{"Postponed", "Cancelled", "Suspended", "Final"} {
		game.Status = status
		if got := report(); len(got.Events) != 0 || got.GeneratedCount != 0 {
			t.Fatalf("%s leaked to feeds", status)
		}
	}
	game.Status = ""
	x.SourceURL = ""
	x.refresh()
	if got := report(); got.GeneratedCount != 0 || !got.Events[0].AwaitingGuide {
		t.Fatal("correction survived guide replacement")
	}
}
