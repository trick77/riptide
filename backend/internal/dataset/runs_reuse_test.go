package dataset_test

import (
	"testing"
	"time"
)

// Jenkins restarts BUILD_NUMBER at 1 when a deleted multibranch job comes
// back: two runs then share a run_id, and each takes the agent time of its
// own STARTED event only.
func TestRunAgentTimeReusedRunID(t *testing.T) {
	t.Parallel()
	const pipeline = "kasse-api/feature%2Fkas-8"
	oldStart, newStart := days(-20), days(2)

	type event struct {
		phase   string
		started time.Time
		agent   time.Duration // after the start; none when 0
	}
	for _, c := range []struct {
		name   string
		events []event
		want   map[time.Time]time.Duration // run start → agent time after it, 0 for none
	}{
		{"one run", []event{
			{"STARTED", newStart, 3 * time.Minute},
			{"COMPLETED", newStart, 0},
		}, map[time.Time]time.Duration{newStart: 3 * time.Minute}},
		{"two lives", []event{
			{"STARTED", oldStart, 7 * time.Minute},
			{"COMPLETED", oldStart, 0},
			{"STARTED", newStart, 3 * time.Minute},
			{"COMPLETED", newStart, 0},
		}, map[time.Time]time.Duration{oldStart: 7 * time.Minute, newStart: 3 * time.Minute}},
		// Notifications are best-effort: with its own STARTED lost, a run
		// has no agent time rather than the other life's.
		{"new STARTED lost", []event{
			{"STARTED", oldStart, 7 * time.Minute},
			{"COMPLETED", oldStart, 0},
			{"COMPLETED", newStart, 0},
		}, map[time.Time]time.Duration{oldStart: 7 * time.Minute, newStart: 0}},
		{"old STARTED lost", []event{
			{"COMPLETED", oldStart, 0},
			{"STARTED", newStart, 3 * time.Minute},
			{"COMPLETED", newStart, 0},
		}, map[time.Time]time.Duration{oldStart: 0, newStart: 3 * time.Minute}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			st, pool := migrated(t)
			s := &seeder{t: t, pool: pool}
			for _, e := range c.events {
				var agent, finished *time.Time
				occurred := e.started
				if e.agent != 0 {
					a := e.started.Add(e.agent)
					agent = &a
				}
				if e.phase == "COMPLETED" {
					occurred = e.started.Add(10 * time.Minute)
					finished = &occurred
				}
				s.exec(`INSERT INTO pipeline_events (delivery_id, source, pipeline_name, run_id, phase, commit_sha,
					started_at, agent_started_at, finished_at, occurred_at, team, payload)
					VALUES ($1, 'jenkins', $2, '1', $3, $4, $5, $6, $7, $8, $9, '{}')`,
					s.id(), pipeline, e.phase, sha("1"), e.started, agent, finished, occurred, team)
			}

			// The new life alone in the window, then both.
			for _, from := range []time.Time{t0, days(-28)} {
				got := map[time.Time]time.Duration{}
				for _, r := range load(t, st, from, days(28)).Runs {
					var wait time.Duration
					if r.AgentStartedAt != nil {
						wait = r.AgentStartedAt.Sub(*r.StartedAt)
					}
					got[r.StartedAt.UTC()] = wait
				}
				for started, want := range c.want {
					if started.Before(from) {
						continue
					}
					if wait, ok := got[started]; !ok || wait != want {
						t.Errorf("window from %v: run of %v: agent after %v (read: %v), want %v", from, started, wait, ok, want)
					}
				}
			}
		})
	}
}
