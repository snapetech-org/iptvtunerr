package tuner

import (
	"context"
	"encoding/xml"
	"strings"
	"time"

	"github.com/snapetech/iptvtunerr/internal/sports"
)

// A changed schedule invalidates the old association immediately. Let the
// normal XMLTV worker coalesce refreshes. Feed reads never call upstream.
func (s *Server) refreshSports(ctx context.Context, settings sports.AutomationSettings, force bool) (sports.Snapshot, error) {
	now := time.Now().UTC()
	snapshot, err := s.Sports.RefreshWindow(ctx, settings.Datasets, now.Add(-time.Duration(settings.PastHours)*time.Hour), now.Add(time.Duration(settings.LookaheadDays)*24*time.Hour), force)
	if snapshot.KickoffChanged && s.xmltv != nil {
		s.xmltv.TriggerRefresh("sports-reschedule")
	}
	return snapshot, err
}

func confirmsKickoff(event sports.Event, p xmlProgramme, channelName string, start, stop time.Time) bool {
	// XMLTV frequently rounds seconds. A broad window, an overlapping stop
	// or a channel name by itself cannot confirm a revised game.
	if !start.Truncate(time.Minute).Equal(event.StartsAt.Truncate(time.Minute)) ||
		stop.Before(event.StartsAt.Add(30*time.Minute)) || !stop.Before(event.StartsAt.Add(8*time.Hour)) {
		return false
	}
	title := strings.TrimSpace(p.Title.Value)
	if strings.EqualFold(title, strings.TrimSpace(channelName)) {
		title = "" // includes synthesized event placeholders
	}
	text := strings.Join([]string{title, p.SubTitle.Value, p.Desc.Value}, " ")
	return textHasTeam(text, event.HomeTeam, event.HomeTeamCode) && textHasTeam(text, event.AwayTeam, event.AwayTeamCode)
}

type sportsRevisionIndex map[int64][]sports.Event

func (s *Server) revisedSportsEvents() sportsRevisionIndex {
	if s.Sports == nil {
		return nil
	}
	settings := s.sportsSettings()
	if !settings.Enabled {
		return nil
	}
	index := make(sportsRevisionIndex)
	for _, event := range s.sportsSnapshot(settings).Events {
		if event.RescheduledAt != nil && !event.ScheduleConflict && !eventIsCancelled(event) && !eventIsFinished(event) {
			minute := event.StartsAt.Unix() / 60
			index[minute] = append(index[minute], event)
		}
	}
	return index
}

// Provider priority can hide a corrected external programme behind an
// overlapping old listing. Save only evidence for active revisions alongside
// the merged XML, without changing the regular guide or retaining raw feeds.
func (index sportsRevisionIndex) corrections(tvgID, xmlID, name string, cutoff time.Time, sources ...*parsedEPG) []xmlProgramme {
	if len(index) == 0 {
		return nil
	}
	var out []xmlProgramme
	for _, source := range sources {
		if source == nil {
			continue
		}
		channel := source.programmes[strings.ToLower(strings.TrimSpace(tvgID))]
		if channel == nil {
			continue
		}
		for i, win := range channel.windows {
			events := index[win.start.Unix()/60]
			if len(events) == 0 || i >= len(channel.nodes) || (!cutoff.IsZero() && win.start.After(cutoff)) {
				continue
			}
			var p xmlProgramme
			if xml.Unmarshal([]byte("<programme>"+channel.nodes[i].InnerXML+"</programme>"), &p) != nil {
				continue
			}
			for _, event := range events {
				if confirmsKickoff(event, p, name, win.start, win.stop) {
					p.Channel, p.Start, p.Stop = xmlID, formatXMLTVTime(win.start), formatXMLTVTime(win.stop)
					out = append(out, p)
					break
				}
			}
		}
	}
	return out
}
