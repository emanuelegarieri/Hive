// package main

// import (
// 	"sort"
// 	"time"
// )

type ZonedSession struct {
	ID       string
	Start    string // YYYY-MM-DD HH:MM
	End      string // YYYY-MM-DD HH:MM
	Timezone string // ±HH:MM
}

func BuildConflictMap(sessions []ZonedSession) map[string][]string {
	mappa := make(map[string][]string)
	for i := range sessions {
		for j := range sessions {
			if i == j {
				continue
			}
			start_i, err := time.Parse("2006-01-02 15:04-07:00", (sessions[i].Start + sessions[i].Timezone))
			if err != nil {
				continue
			}

			end_i, err := time.Parse("2006-01-02 15:04-07:00", (sessions[i].End + sessions[i].Timezone))
			if err != nil {
				continue
			}

			start_j, err := time.Parse("2006-01-02 15:04-07:00", (sessions[j].Start + sessions[j].Timezone))
			if err != nil {
				continue
			}

			end_j, err := time.Parse("2006-01-02 15:04-07:00", (sessions[j].End + sessions[j].Timezone))
			if err != nil {
				continue
			}

			if !start_i.Before(end_i) || !start_j.Before(end_j) {
				continue
			}

			if start_i.Before(end_j) && start_j.Before(end_i) {
				mappa[sessions[i].ID] = append(
					mappa[sessions[i].ID], sessions[j].ID,
				)
			}
		}
	}

	for id := range mappa {
		sort.Strings(mappa[id])
	}

	return mappa
}
