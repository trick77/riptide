package dataset_test

import (
	"slices"
	"testing"
	"time"
)

// The documented queries count the PRs riptide counts: a reused branch's PR
// starts at its own commits, a draft never made ready has no review clock,
// and a declared account's PR is nobody's wait.
func TestDocumentedPRQueriesOnTheOddPRs(t *testing.T) {
	t.Parallel()
	_, pool := migrated(t)
	s := &seeder{t: t, pool: pool}
	reviewed := func(id int64, author, branch string, opened time.Time, draft bool) {
		s.pr(prEvent{event: "pr:opened", repo: kasseAPI, id: id, author: author, branch: branch, draft: draft, at: opened})
		s.pr(prEvent{event: "pr:reviewer:approved", repo: kasseAPI, id: id, author: "rita", branch: branch, draft: draft,
			at: opened.Add(6 * time.Hour)})
		s.pr(prEvent{event: "pr:merged", repo: kasseAPI, id: id, author: author, branch: branch, draft: draft,
			at: opened.Add(12 * time.Hour)})
	}
	const branch = "feature/train"
	s.push(kasseAPI, branch, days(-70), commit{sha: sha("a"), authored: days(-71)})
	reviewed(20, "dev-anna", branch, days(-69), false)
	s.push(kasseAPI, branch, days(-10), commit{sha: sha("b"), authored: days(-11)})
	reviewed(21, "dev-anna", branch, days(-9), false)
	// Its ready event never came.
	reviewed(22, "dev-anna", "feature/draft", days(-8), true)
	// Declared by a pipeline, on an ordinary branch: the ingest saw no bot.
	reviewed(23, "ci-user", "sync/config", days(-7), false)
	s.run(run{pipeline: "kasse-api", runID: "1", status: "SUCCESS", commit: sha("b"), actor: "ci-user", started: days(-9)})

	want := map[int32]float64{1: 2 * 86400, 2: 6 * 3600, 3: 6 * 3600}
	rows := docRows(t, pool, "#### Lead-time breakdown query",
		`SELECT step, prs, extract(epoch FROM p50)::float8, extract(epoch FROM p90)::float8 FROM (%s) q`)
	if len(rows) != 3 {
		t.Fatalf("stages = %v", rows)
	}
	for _, r := range rows {
		step := r[0].(int32)
		if r[1].(int64) != 2 || r[2].(float64) != want[step] || r[3].(float64) != want[step] {
			t.Errorf("stage %d = %v, want 2 PRs, %.0fs", step, r[1:], want[step])
		}
	}

	var ids []int64
	for _, r := range docRows(t, pool, "#### Pickup-time query", `SELECT pr_id FROM (%s) q ORDER BY pr_id`) {
		ids = append(ids, r[0].(int64))
	}
	if !slices.Equal(ids, []int64{20, 21}) {
		t.Errorf("pickup PRs = %v, want 20 and 21", ids)
	}
}
