package app

import (
	"log"
	"sort"
	"time"

	"cfvgtuai/internal/codeforces"
	"cfvgtuai/internal/config"
	"cfvgtuai/internal/telegram"
)

type Tracker struct {
	startedAtSeconds     int64
	processedSubmissions map[int]bool
	wrongAttempts        map[string]int
}

func NewTracker(startedAt time.Time) *Tracker {
	return &Tracker{
		startedAtSeconds:     startedAt.Unix(),
		processedSubmissions: make(map[int]bool),
		wrongAttempts:        make(map[string]int),
	}
}

func (tracker *Tracker) processSubmission(submission codeforces.Submission, handle string, notify func(codeforces.Submission, string, int)) {
	if submission.CreationTimeSeconds < tracker.startedAtSeconds || tracker.processedSubmissions[submission.ID] {
		return
	}

	problemID := submission.Problem.Name
	if submission.Verdict == "OK" {
		notify(submission, handle, tracker.wrongAttempts[problemID])
		delete(tracker.wrongAttempts, problemID)
	} else {
		tracker.wrongAttempts[problemID]++
	}
	tracker.processedSubmissions[submission.ID] = true
}

func Run(cfg *config.Config, startedAt time.Time) {
	cfClient := codeforces.NewClient()
	tgNotifier, err := telegram.NewNotifier(cfg.TelegramToken, cfg.TelegramChatID)
	if err != nil {
		log.Fatalf("failed to create telegram notifier: %v", err)
	}

	tracker := NewTracker(startedAt)

	for {
		nextPoll := time.Now().Add(cfg.PollingInterval)
		for _, handle := range cfg.CodeforcesHandles {
			submissions, err := cfClient.GetUserSubmissions(handle)
			if err != nil {
				log.Printf("failed to get submissions for %s: %v", handle, err)
				continue
			}

			sort.Slice(submissions, func(i, j int) bool {
				return submissions[i].CreationTimeSeconds < submissions[j].CreationTimeSeconds
			})

			for _, submission := range submissions {
				tracker.processSubmission(submission, handle, tgNotifier.Notify)
			}
		}
		time.Sleep(time.Until(nextPoll))
	}
}
