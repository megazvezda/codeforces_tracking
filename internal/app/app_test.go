package app

import (
	"reflect"
	"testing"
	"time"

	"cfvgtuai/internal/codeforces"
)

func TestTrackerProcessesSubmissionsFromStartup(t *testing.T) {
	const startedAtSeconds = 1_700_000_000
	tracker := NewTracker(time.Unix(startedAtSeconds, 500_000_000))

	type notification struct {
		id            int
		handle        string
		wrongAttempts int
	}
	var notifications []notification
	notify := func(submission codeforces.Submission, handle string, wrongAttempts int) {
		notifications = append(notifications, notification{submission.ID, handle, wrongAttempts})
	}

	problem := codeforces.Problem{Name: "Problem A"}
	submissions := []codeforces.Submission{
		{ID: 1, Problem: problem, Verdict: "OK", CreationTimeSeconds: startedAtSeconds - 2},
		{ID: 2, Problem: problem, Verdict: "WRONG_ANSWER", CreationTimeSeconds: startedAtSeconds - 1},
		{ID: 3, Problem: problem, Verdict: "WRONG_ANSWER", CreationTimeSeconds: startedAtSeconds},
		{ID: 4, Problem: problem, Verdict: "OK", CreationTimeSeconds: startedAtSeconds + 1},
	}
	for poll := 0; poll < 2; poll++ {
		for _, submission := range submissions {
			tracker.processSubmission(submission, "alice", notify)
		}
	}

	want := []notification{{id: 4, handle: "alice", wrongAttempts: 1}}
	if !reflect.DeepEqual(notifications, want) {
		t.Errorf("notifications = %+v, want %+v", notifications, want)
	}
	if len(tracker.wrongAttempts) != 0 {
		t.Errorf("wrong attempts after accepted submission = %v, want empty", tracker.wrongAttempts)
	}
}
