package metrics

import (
	"cmp"
	"slices"
	"time"

	"github.com/trick77/riptide/internal/dataset"
)

// The PRs open at the dataset's end: now on the page, the period's end in the
// assessment and the previous period. Every other PR number counts a PR once
// it is merged, so a PR left open for weeks is in none of them: this is
// where it shows, per repo, with what it waits on.
const (
	// OpenLongDays: a PR open this many days or more is long open. Chosen,
	// not measured (2026-11-15: open "for days or even a week++" is the
	// congestion to see).
	OpenLongDays = 7
	// OpenJamMin: a repo with this many long-open PRs is jammed. Up to three
	// are single PRs left lying, not a queue, and a PR whose close event
	// Bitbucket never delivered (it happens, 2026-11-16) is one more long
	// open PR: alone it never makes a jam. Chosen, not measured; 3 until
	// 2026-11-18 (user: raised to 4).
	OpenJamMin = 4
	// OpenInactiveDays: an open PR with no event this many days is
	// inactive, counted apart, not open. riptide cannot tell a lost close
	// event from a PR nobody touches; without this, the lost ones pile up
	// for good. Chosen, not measured: well past OpenLongDays, so a PR is
	// long open for weeks before it can go inactive.
	OpenInactiveDays = 30
	// openTop: the repos kept past the long-open ones.
	openTop = 8
)

// What an open PR waits on, one each, the first that applies.
const (
	// WaitDraft: still a draft, its author's.
	WaitDraft = "draft"
	// WaitChanges: a reviewer asked for changes.
	WaitChanges = "changes"
	// WaitMerge: approved, not merged.
	WaitMerge = "merge"
	// WaitReview: looked at, not approved.
	WaitReview = "review"
	// WaitFirstReview: nobody looked at it yet.
	WaitFirstReview = "first_review"
	// WaitInactive: no event for OpenInactiveDays; the PR table's word
	// only, never counted as a wait.
	WaitInactive = "inactive"
)

// waitsOn is what an open PR waits on. A reviewer's needs-work holds the
// PR whatever another approved: Bitbucket blocks the merge on it.
func waitsOn(pr dataset.OpenPR) string {
	switch {
	case pr.Draft:
		return WaitDraft
	case pr.NeedsWork:
		return WaitChanges
	case pr.Approved:
		return WaitMerge
	case pr.Touched:
		return WaitReview
	}
	return WaitFirstReview
}

// Waiting counts open PRs by what they wait on.
type Waiting struct {
	Draft       int `json:"draft"`
	FirstReview int `json:"first_review"`
	Review      int `json:"review"`
	Changes     int `json:"changes"`
	Merge       int `json:"merge"`
}

func (w *Waiting) add(on string) {
	switch on {
	case WaitDraft:
		w.Draft++
	case WaitFirstReview:
		w.FirstReview++
	case WaitReview:
		w.Review++
	case WaitChanges:
		w.Changes++
	case WaitMerge:
		w.Merge++
	}
}

func (w *Waiting) plus(o Waiting) {
	w.Draft += o.Draft
	w.FirstReview += o.FirstReview
	w.Review += o.Review
	w.Changes += o.Changes
	w.Merge += o.Merge
}

// first ranks true before false in a sort.
func first(b bool) int {
	if b {
		return -1
	}
	return 0
}

// OpenRepo is one repo's open PRs, the inactive ones apart.
type OpenRepo struct {
	Repo string `json:"repo"`
	Open int    `json:"open"`
	// Long are those open OpenLongDays or more.
	Long int `json:"long"`
	// Jammed: Long reaches OpenJamMin.
	Jammed bool `json:"jammed"`
	// Age is over the repo's open PRs: the median, never the oldest, which
	// one PR alone decides.
	Age     Spread  `json:"age"`
	Waiting Waiting `json:"waiting"`
	// LongWaiting is what the long-open ones wait on.
	LongWaiting Waiting `json:"long_waiting"`
	Inactive    int     `json:"inactive"`
}

// OpenPRs are the PRs open at the dataset's end: GitOps promotions left out,
// bots left out. Open, Long, Age and the waits leave the inactive and the
// unknown ones out.
type OpenPRs struct {
	// At is the instant: the dataset's end, now on the page (the running
	// week's dataset), the period's end in the assessment.
	At           time.Time `json:"at"`
	LongDays     int       `json:"long_days"`
	JamMin       int       `json:"jam_min"`
	InactiveDays int       `json:"inactive_days"`
	Open         int       `json:"open"`
	Long         int       `json:"long"`
	// Jammed counts the jammed repos, JammedLong their long-open PRs.
	Jammed     int `json:"jammed"`
	JammedLong int `json:"jammed_long"`
	Inactive   int `json:"inactive"`
	// Unknown are the PRs whose state is unknown (dataset.OpenPR.Unknown):
	// last heard of before Bitbucket's events were lost, nothing since.
	// Counted apart, in no other number, inactive ones included.
	Unknown int     `json:"unknown"`
	Age     Spread  `json:"age"`
	Waiting Waiting `json:"waiting"`
	// LongWaiting is what the long-open ones wait on, JammedWaiting the
	// jammed repos' long-open ones.
	LongWaiting   Waiting `json:"long_waiting"`
	JammedWaiting Waiting `json:"jammed_waiting"`
	// Repos: the repos with an open PR, inactive ones aside; the jammed
	// first, then by long-open PRs, then by the median age; the top openTop
	// and every one with a long-open PR.
	Repos []OpenRepo `json:"repos"`
	// all are Repos before the cut: the assessment reads every repo.
	all []OpenRepo
}

// openAge is an open PR's age at the instant, since its last turn ready:
// time as a draft is its author's, not the team's (user, 2026-11-20). Nil
// for a draft; never negative.
func openAge(pr dataset.OpenPR, at time.Time) *float64 {
	if pr.Draft || pr.ReadySince == nil {
		return nil
	}
	return new(max(at.Sub(*pr.ReadySince).Seconds(), 0))
}

// orZero is a number's value for a sort, one without a value (the median of
// a repo of drafts alone) at 0.
func orZero(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// openIdle is the time since an open PR's last event; never negative.
func openIdle(pr dataset.OpenPR, at time.Time) float64 {
	return max(at.Sub(pr.LastEventAt).Seconds(), 0)
}

// openInactive: no event for OpenInactiveDays. Never a draft: a draft may
// lie as long as its author wants (user, 2026-11-18).
func openInactive(pr dataset.OpenPR, at time.Time) bool {
	return !pr.Draft && openIdle(pr, at) >= OpenInactiveDays*24*60*60
}

// openLong: open OpenLongDays or more, waiting on the team. Never a draft:
// it waits on its author, so it is no congestion and makes no jam.
func openLong(pr dataset.OpenPR, at time.Time) bool {
	age := openAge(pr, at)
	return age != nil && *age >= OpenLongDays*24*60*60
}

// openPRs is the dataset's PRs open at its end, for the page's filter.
func openPRs(ds *dataset.Dataset, f filter) []dataset.OpenPR {
	var out []dataset.OpenPR
	for _, pr := range ds.OpenPRs {
		if f.inKey(pr.Project) && !pr.Bot {
			out = append(out, pr)
		}
	}
	return out
}

func openSection(ds *dataset.Dataset, f filter) OpenPRs {
	at := ds.Meta.To
	out := OpenPRs{At: at, LongDays: OpenLongDays, JamMin: OpenJamMin, InactiveDays: OpenInactiveDays,
		Repos: []OpenRepo{}}
	var ages []float64
	type repoAcc struct {
		row  OpenRepo
		ages []float64
	}
	repos := map[string]*repoAcc{}
	for _, pr := range openPRs(ds, f) {
		// Maybe merged or declined long ago: neither open nor inactive, and
		// no repo's row.
		if pr.Unknown {
			out.Unknown++
			continue
		}
		r := repos[pr.Repo]
		if r == nil {
			r = &repoAcc{row: OpenRepo{Repo: pr.Repo}}
			repos[pr.Repo] = r
		}
		if openInactive(pr, at) {
			out.Inactive++
			r.row.Inactive++
			continue
		}
		age, on := openAge(pr, at), waitsOn(pr)
		out.Open++
		r.row.Open++
		out.Waiting.add(on)
		r.row.Waiting.add(on)
		if openLong(pr, at) {
			out.Long++
			r.row.Long++
			out.LongWaiting.add(on)
			r.row.LongWaiting.add(on)
		}
		// A draft has no age: open, in no median.
		if age != nil {
			ages = append(ages, *age)
			r.ages = append(r.ages, *age)
		}
	}
	out.Age = spread(ages)
	rows := make([]OpenRepo, 0, len(repos))
	for _, r := range repos {
		// A repo with inactive PRs alone: in the inactive count only.
		if r.row.Open == 0 {
			continue
		}
		r.row.Age = spread(r.ages)
		r.row.Jammed = r.row.Long >= OpenJamMin
		if r.row.Jammed {
			out.Jammed++
			out.JammedLong += r.row.Long
			out.JammedWaiting.plus(r.row.LongWaiting)
		}
		rows = append(rows, r.row)
	}
	slices.SortFunc(rows, func(a, b OpenRepo) int {
		return cmp.Or(cmp.Compare(first(a.Jammed), first(b.Jammed)), cmp.Compare(b.Long, a.Long),
			cmp.Compare(orZero(b.Age.P50), orZero(a.Age.P50)), cmp.Compare(b.Inactive, a.Inactive), cmp.Compare(a.Repo, b.Repo))
	})
	out.all = rows
	for i, r := range rows {
		if i < openTop || r.Long > 0 {
			out.Repos = append(out.Repos, r)
		}
	}
	return out
}
