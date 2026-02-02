package main

import (
	"os"
	"time"

	ical "github.com/arran4/golang-ical"
	"go.mattglei.ch/timber"
)

func main() {
	timber.Timezone(time.Local)
	timber.TimeFormat("03:04:05")

	cal, err := ical.ParseCalendarFromUrl(os.Getenv("ENDPOINT"))
	if err != nil {
		timber.Fatal(err, "failed to parse calendar from url")
	}

	var (
		now      = time.Now().In(time.Local)
		dayStart = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		dayEnd   = dayStart.Add(24 * time.Hour)
	)

	for _, event := range cal.Events() {
		summaryProperty := event.GetProperty(ical.ComponentPropertySummary)
		summary := summaryProperty.Value

		start, err := event.GetStartAt()
		if err != nil {
			timber.Fatal(err, "failed to get start for", summary)
		}
		if !start.Before(dayStart) && start.Before(dayEnd) {
			timber.Debug(summary)
		}
	}
}
