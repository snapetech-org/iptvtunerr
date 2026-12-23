package sports

import "time"

const cacheRetention = 15 * 24 * time.Hour

// A date can lose a fixture before its new date is fetched. Keep only the
// timing evidence, never a playable event, across that gap and restarts.
type departure struct {
	Start    time.Time  `json:"start"`
	Seen     time.Time  `json:"seen"`
	Previous *time.Time `json:"previous,omitempty"`
	Changed  *time.Time `json:"changed,omitempty"`
	Conflict bool       `json:"conflict,omitempty"`
}

func sameKickoff(a, b time.Time) bool { return a.Truncate(time.Minute).Equal(b.Truncate(time.Minute)) }

func cloneEvent(event Event) Event {
	if event.PreviousStart != nil {
		start := *event.PreviousStart
		event.PreviousStart = &start
	}
	if event.RescheduledAt != nil {
		changed := *event.RescheduledAt
		event.RescheduledAt = &changed
	}
	return event
}

func (s *Service) storeEntries(updates []cacheEntry) bool {
	if len(updates) == 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := time.Now().Add(-cacheRetention)
	for key, old := range s.entries {
		if old.FetchedAt.Before(cutoff) {
			delete(s.entries, key)
		}
	}
	for id, old := range s.departures {
		if old.Seen.Before(cutoff) {
			delete(s.departures, id)
		}
	}
	changed := s.applyEntriesLocked(updates)
	s.lastSuccess = updates[len(updates)-1].FetchedAt
	if err := s.saveLocked(); err != nil {
		s.lastError = "schedule cache could not be saved"
	}
	return changed
}

// Apply a whole refresh atomically. Retire duplicates across *all* dates
// before any time filtering, including dates that failed to refresh. This
// prevents an older copy from resurfacing when a moved game leaves the window.
func (s *Service) applyEntriesLocked(updates []cacheEntry) bool {
	if s.departures == nil {
		s.departures = make(map[string]departure)
	}
	type location struct{ date, row int }
	winners := make(map[string]location)
	replaced := make(map[string]bool)
	for i, entry := range updates {
		replaced[cacheKey(entry.Dataset, entry.Date)] = true
		for j, event := range entry.Events {
			if prev, ok := winners[event.ID]; ok {
				other := updates[prev.date].Events[prev.row]
				if !sameKickoff(event.StartsAt, other.StartsAt) || other.ScheduleConflict {
					updates[i].Events[j].ScheduleConflict = true
				}
			}
			winners[event.ID] = location{i, j}
		}
	}
	for key, entry := range s.entries {
		keep := entry.Events[:0]
		for _, event := range entry.Events {
			if !replaced[key] {
				pos, updated := winners[event.ID]
				// Today's bucket can be polled more often than tomorrow's.
				// A replay of the retired slot alone cannot roll the game back.
				if updated && event.PreviousStart != nil && !event.ScheduleConflict {
					incoming := updates[pos.date].Events[pos.row]
					if sameKickoff(incoming.StartsAt, *event.PreviousStart) && !incoming.ScheduleConflict {
						delete(winners, event.ID)
						updated = false
					}
				}
				if !updated {
					keep = append(keep, event)
					continue
				}
			}
			s.departures[event.ID] = departure{Start: event.StartsAt, Seen: entry.FetchedAt, Previous: event.PreviousStart, Changed: event.RescheduledAt, Conflict: event.ScheduleConflict}
		}
		entry.Events = keep
		s.entries[key] = entry
	}

	changed := false
	for i, entry := range updates {
		keep := entry.Events[:0]
		for j, event := range entry.Events {
			if win, ok := winners[event.ID]; !ok || win != (location{i, j}) {
				continue
			}
			if old, ok := s.departures[event.ID]; ok {
				if !sameKickoff(old.Start, event.StartsAt) {
					event.PreviousStart = &old.Start
					observed := entry.FetchedAt
					event.RescheduledAt = &observed
					changed = true
				} else if event.PreviousStart == nil {
					event.PreviousStart, event.RescheduledAt = old.Previous, old.Changed
				}
				if old.Conflict && !event.ScheduleConflict {
					if event.RescheduledAt == nil {
						observed := entry.FetchedAt
						event.RescheduledAt = &observed
					}
					changed = true
				}
				delete(s.departures, event.ID)
			}
			keep = append(keep, event)
		}
		entry.Events = keep
		s.entries[cacheKey(entry.Dataset, entry.Date)] = entry
	}
	return changed
}
