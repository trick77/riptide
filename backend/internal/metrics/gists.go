package metrics

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/trick77/riptide/internal/dataset"
)

// A gist is what a block of the page says in one sentence while it is
// closed: which sentence, and the numbers in it. The numbers are the open
// block's own, taken from its section or put together from what it shows
// (hotspots' share of the failed time, spend per PR), never counted another
// way; the page words and formats them. A gist judges nothing: a verdict in
// it is the section's own Change.

// Gist blocks, in the page's order. Vocabulary, keys and facts per block:
// docs/metrics.md, "Gists".
const (
	BlockThroughput    = "throughput"
	BlockRepos         = "repos"
	BlockFlow          = "flow"
	BlockReview        = "review"
	BlockOpenPRs       = "open_prs"
	BlockBuildDuration = "build_duration"
	BlockBuildAgents   = "build_agents"
	BlockBuildHotspots = "build_hotspots"
	BlockDeploys       = "deploys"
	BlockMix           = "mix"
	BlockCosts         = "costs"
	BlockFacts         = "facts"
)

// gistBlocks are the blocks in the page's order.
var gistBlocks = []string{BlockThroughput, BlockRepos, BlockFlow, BlockReview, BlockOpenPRs, BlockBuildDuration,
	BlockBuildAgents, BlockBuildHotspots, BlockDeploys, BlockMix, BlockCosts, BlockFacts}

// Gist keys (Gist.Key). Default and empty exist in every block, the rest
// where the block's default sentence would name a number that is not there.
const (
	GistDefault = "default"
	// GistEmpty: the block has nothing to show; no facts.
	GistEmpty = "empty"
	// GistNoPrevious: the default sentence without its comparison.
	GistNoPrevious = "no_previous"
	// GistMergedCompared: the merged PRs compare, their size does not.
	// GistNoSize, GistNoSizeNoPrevious: no merged PR has a size.
	GistMergedCompared   = "merged_compared"
	GistNoSize           = "no_size"
	GistNoSizeNoPrevious = "no_size_no_previous"
	// GistNoneFlagged: no repo is past a threshold. Never "all fine": the
	// fact beside it says how many could not be judged.
	GistNoneFlagged = "none_flagged"
	// GistNoProd: no merged PR has a time to production, so no stage is the
	// longest (Chain.ReachesProd).
	GistNoProd = "no_prod"
	// GistNoneLong: PRs are open, none for long.
	GistNoneLong = "none_long"
	// GistNoDuration: runs, but no green one to time.
	GistNoDuration = "no_duration"
	// GistNoSlowest: no repo with enough timed runs to rank.
	GistNoSlowest = "no_slowest"
	// GistLongWait: the agent-wait hint's rule fires (longAgentWait).
	GistLongWait = "long_wait"
	// GistNoFailedTime: hotspots, but no failed CI time to take a share of.
	GistNoFailedTime = "no_failed_time"
	// GistNone: repos were compared, none is a hotspot. GistNotCompared: no
	// repo had the runs in both periods.
	GistNone        = "none"
	GistNotCompared = "not_compared"
	// GistNotReporting: the block's source does not report for the team.
	GistNotReporting = "not_reporting"
	// GistMaybeUnattributed: a product without a deploy of its own while
	// deploys of no known product are there
	// (DeployFrequency.MaybeUnattributed).
	GistMaybeUnattributed = "maybe_unattributed"
	// GistNoneSucceeded: deploys finished, every one of them failed.
	GistNoneSucceeded = "none_succeeded"
	// GistNoMerged: spend, but no merged PR to spread it over.
	GistNoMerged = "no_merged"
)

// gistTop is how many names or shares a gist lists.
const gistTop = 3

// Gist is one block's sentence. Which facts a key carries, and their order,
// is fixed; only the numbered ones (repo_1, share_1, ...) may be fewer than
// gistTop.
type Gist struct {
	Block string     `json:"block"`
	Key   string     `json:"key"`
	Facts []GistFact `json:"facts"`
}

// GistFact is one number or name of a gist's sentence. Not the assessment's
// Fact: it names things (Name), and needs no label for the model.
type GistFact struct {
	// ID is unique within the gist; the sentence refers to it.
	ID string `json:"id"`
	// Unit is of Value and Prev, one of the facts' units or UnitLines; empty
	// for a fact that is a name only.
	Unit  string   `json:"unit"`
	Value *float64 `json:"value"`
	// Prev is the previous period's value; null where the periods do not
	// compare. Never null where the key's sentence compares.
	Prev *float64 `json:"prev"`
	// Verdict is the section's Change's, none without one.
	Verdict string `json:"verdict"`
	// Name is what the value is of, or the name itself: a repo, a stage of
	// the breakdown (Stage*), a run kind (Kind*), a change type, the
	// production stage. Empty where the ID says it all.
	Name string `json:"name"`
}

func gistFact(id, unit string, v *float64) GistFact {
	return GistFact{ID: id, Unit: unit, Value: v, Verdict: ChangeNone}
}

func (f GistFact) of(name string) GistFact {
	f.Name = name
	return f
}

// against is f with c's previous value and verdict.
func (f GistFact) against(c Change) GistFact {
	f.Prev, f.Verdict = c.Prev, c.Verdict
	return f
}

func gist(block, key string, facts ...GistFact) Gist {
	if facts == nil {
		facts = []GistFact{}
	}
	return Gist{Block: block, Key: key, Facts: facts}
}

// gists are the page's gists, one per block, from the sections as the page
// shows them (m) and the previous period's (pm). ds and running are the
// period's and the running week's datasets, for what no section holds: the
// facts tables' sizes, the pipeline's silence at the period's end.
func gists(ds, prev, running *dataset.Dataset, m, pm Metrics, f filter) []Gist {
	silent := silentEnd(ds.Meta.DataEnd.Pipeline, m.Period.To)
	out := []Gist{
		throughputGist(m, pm),
		reposGist(m.Repos),
		flowGist(m, pm, lostEvents(ds, prev)),
		reviewGist(m),
		openPRsGist(m.OpenPRs),
		buildDurationGist(m),
		buildAgentsGist(m.Build, silent),
		buildHotspotsGist(m),
		deploysGist(m.Delivery),
		mixGist(m.Review),
		costsGist(m.Costs),
		factsGist(ds, running, f),
	}
	// Nothing to show because nobody reported is no "none in the period".
	bitbucket, ci := ds.Meta.DataStart.Bitbucket, ds.Meta.BuildDataFrom
	for i := range out {
		g, reported := &out[i], true
		switch g.Block {
		case BlockThroughput, BlockMix:
			reported = startedBefore(bitbucket, m.Period.To)
		case BlockOpenPRs:
			reported = startedBefore(bitbucket, m.OpenPRs.At)
		case BlockBuildDuration, BlockBuildAgents, BlockBuildHotspots:
			reported = startedBefore(ci, m.Period.To)
		}
		if g.Key == GistEmpty && !reported {
			g.Key = GistNotReporting
		}
	}
	return out
}

func throughputGist(m, pm Metrics) Gist {
	th, c := m.Throughput, m.Comparison
	if th.Merged == 0 {
		return gist(BlockThroughput, GistEmpty)
	}
	// The rate's verdict is the count's: where the rates compare, both
	// periods are whole and equally long.
	merged := gistFact("merged", UnitCount, f64(th.Merged))
	compared := c.MergedPerWeek.Prev != nil
	if compared {
		merged.Prev, merged.Verdict = f64(pm.Throughput.Merged), c.MergedPerWeek.Verdict
	}
	size := gistFact("batch_size", UnitLines, th.BatchSize.P50).against(c.BatchSize)
	switch {
	case size.Value == nil && compared:
		return gist(BlockThroughput, GistNoSize, merged)
	case size.Value == nil:
		return gist(BlockThroughput, GistNoSizeNoPrevious, merged)
	case !compared:
		return gist(BlockThroughput, GistNoPrevious, merged, size)
	case size.Prev == nil:
		return gist(BlockThroughput, GistMergedCompared, merged, size)
	}
	return gist(BlockThroughput, GistDefault, merged, size)
}

func reposGist(v RepoView) Gist {
	if len(v.Rows) == 0 {
		return gist(BlockRepos, GistEmpty)
	}
	repos := gistFact("repos", UnitCount, f64(len(v.Rows)))
	flagged, unjudged := 0, 0
	var top []GistFact
	for _, r := range v.Rows {
		if r.Group == RepoGroupUnjudged {
			unjudged++
		}
		if len(r.Flags) == 0 {
			continue
		}
		flagged++
		// The first flagged ones in the ranking's order: a repo without a flag
		// may rank above them (RepoGroupNever), and is not what stands out.
		if len(top) < gistTop {
			top = append(top, gistFact("repo_"+strconv.Itoa(flagged), "", nil).of(r.Repo))
		}
	}
	if flagged == 0 {
		return gist(BlockRepos, GistNoneFlagged, repos, gistFact("unjudged", UnitCount, f64(unjudged)))
	}
	return gist(BlockRepos, GistDefault, append([]GistFact{repos, gistFact("flagged", UnitCount, f64(flagged))}, top...)...)
}

// flowGist names the breakdown's longest stage. lost: Bitbucket's events
// were lost in either period (lostEvents).
func flowGist(m, pm Metrics, lost bool) Gist {
	chain := m.LeadChain
	if !slices.ContainsFunc(chain.Stages, func(s Stage) bool { return s.P50 != nil }) {
		return gist(BlockFlow, GistEmpty)
	}
	i := slices.IndexFunc(chain.Stages, func(s Stage) bool { return s.Hot })
	if i < 0 {
		return gist(BlockFlow, GistNoProd, gistFact("merged", UnitCount, f64(m.Throughput.Merged)))
	}
	hot := chain.Stages[i]
	stage := gistFact("stage", UnitSeconds, hot.P50).of(hot.Key)
	if hot.Key == StageReview {
		stage = stage.against(m.Comparison.ReviewTime)
	} else {
		stage.Prev = prevStage(m, pm, hot, lost)
	}
	if stage.Prev == nil {
		return gist(BlockFlow, GistNoPrevious, stage, gistFact("prs", UnitCount, f64(hot.N)))
	}
	return gist(BlockFlow, GistDefault, stage)
}

// prevStage is the previous period's median of the stage s, a value without
// a verdict: no rule judges a stage. Only where the time to production
// itself compares (its sources, samples and lower bounds), no event was
// lost, the stage rests on lowSample PRs in both, and both periods went
// through the same stage before production, which bounds the last two.
func prevStage(m, pm Metrics, s Stage, lost bool) *float64 {
	if lost || m.Comparison.LeadTime.Prev == nil || s.LowSample ||
		deref(m.LeadChain.PreEnvironment) != deref(pm.LeadChain.PreEnvironment) {
		return nil
	}
	for _, p := range pm.LeadChain.Stages {
		if p.Key == s.Key && !p.LowSample {
			return p.P50
		}
	}
	return nil
}

func reviewGist(m Metrics) Gist {
	r := m.Review.Review
	if r.P50 == nil {
		return gist(BlockReview, GistEmpty)
	}
	t := gistFact("review_time", UnitSeconds, r.P50).against(m.Comparison.ReviewTime)
	if t.Prev == nil {
		return gist(BlockReview, GistNoPrevious, t, gistFact("prs", UnitCount, f64(r.N)))
	}
	return gist(BlockReview, GistDefault, t)
}

func openPRsGist(o OpenPRs) Gist {
	if o.Open == 0 {
		return gist(BlockOpenPRs, GistEmpty)
	}
	open, days := gistFact("open", UnitCount, f64(o.Open)), gistFact("long_days", UnitDays, f64(o.LongDays))
	if o.Long == 0 {
		return gist(BlockOpenPRs, GistNoneLong, open, days)
	}
	return gist(BlockOpenPRs, GistDefault, open, gistFact("long", UnitCount, f64(o.Long)), days)
}

// leadKind is the run kind the build section leads with and its hotspots
// open on: the feature builds developers wait on, the other branches where
// the hint says those hide there, else the first kind with runs. False
// without a run.
func leadKind(b Build) (BuildStats, bool) {
	if len(b.Kinds) == 0 {
		return BuildStats{}, false
	}
	if b.FeatureHint != nil && b.Kinds[0].Kind != KindFeature {
		for _, k := range b.Kinds {
			if k.Kind == KindOther {
				return k, true
			}
		}
	}
	// Kinds come in runKinds' order, feature first.
	return b.Kinds[0], true
}

// kindChange is the kind's comparison, zero when there is none.
func kindChange(m Metrics, kind string) KindChange {
	for _, c := range m.Comparison.Build {
		if c.Kind == kind {
			return c
		}
	}
	return KindChange{Kind: kind}
}

// buildDurationGist has no previous duration: a kind mixes toolchains, so
// its median moves with the mix (KindChange). What compares is each repo
// with itself: how many got slower, of those with enough runs.
func buildDurationGist(m Metrics) Gist {
	b, ok := leadKind(m.Build)
	if !ok {
		return gist(BlockBuildDuration, GistEmpty)
	}
	if b.Duration.P50 == nil {
		return gist(BlockBuildDuration, GistNoDuration, gistFact("runs", UnitCount, f64(b.Runs)).of(b.Kind))
	}
	duration := gistFact("duration", UnitSeconds, b.Duration.P50).of(b.Kind)
	var slowest *GistFact
	for _, k := range m.Build.Hotspots.Kinds {
		if k.Kind == b.Kind && len(k.Slowest) > 0 {
			slowest = new(gistFact("slowest", UnitSeconds, k.Slowest[0].Duration.P50).of(k.Slowest[0].Repo))
		}
	}
	c := kindChange(m, b.Kind)
	switch {
	case slowest == nil:
		return gist(BlockBuildDuration, GistNoSlowest, duration, gistFact("runs", UnitCount, f64(b.Duration.N)))
	case c.Compared == 0:
		return gist(BlockBuildDuration, GistNoPrevious, duration, *slowest)
	}
	return gist(BlockBuildDuration, GistDefault, duration, *slowest, gistFact("slower", UnitCount, f64(c.Slower)),
		gistFact("compared", UnitCount, f64(c.Compared)))
}

// longAgentWait: the wait for a build agent is AgentWaitShare of the kind's
// typical build or more, and AgentWaitMinS at least: the platform's
// capacity, not the build.
func longAgentWait(b BuildStats) bool {
	if b.Waiting.N < lowSample || b.Waiting.P50 == nil || b.Duration.P50 == nil || *b.Duration.P50 <= 0 {
		return false
	}
	return *b.Waiting.P50 / *b.Duration.P50 + eps >= AgentWaitShare && *b.Waiting.P50+eps >= AgentWaitMinS
}

// buildAgentsGist names one kind, the lead kind before the others: one the
// hint's rule fires for, else one whose CI reports the agent. silent: the CI
// went quiet before the period's end, and the assessment raises nothing on
// it (gapSignals), so neither does the gist.
func buildAgentsGist(b Build, silent bool) Gist {
	facts := func(k BuildStats) []GistFact {
		return []GistFact{gistFact("wait", UnitSeconds, k.Waiting.P50).of(k.Kind),
			gistFact("duration", UnitSeconds, k.Duration.P50).of(k.Kind),
			gistFact("runs", UnitCount, f64(k.Waiting.N))}
	}
	kinds := b.Kinds
	if lead, ok := leadKind(b); ok {
		kinds = slices.Concat([]BuildStats{lead}, b.Kinds)
	}
	if i := slices.IndexFunc(kinds, longAgentWait); i >= 0 && !silent {
		return gist(BlockBuildAgents, GistLongWait, facts(kinds[i])...)
	}
	if i := slices.IndexFunc(kinds, func(k BuildStats) bool { return k.Waiting.P50 != nil }); i >= 0 {
		return gist(BlockBuildAgents, GistDefault, facts(kinds[i])...)
	}
	return gist(BlockBuildAgents, GistEmpty)
}

// buildHotspotsGist counts one kind's flagged repos, never across kinds: the
// lead kind's, else the first kind's with one, so a hotspot outside the lead
// kind is not passed over as none.
func buildHotspotsGist(m Metrics) Gist {
	lead, ok := leadKind(m.Build)
	if !ok {
		return gist(BlockBuildHotspots, GistEmpty)
	}
	kinds := slices.Concat([]BuildStats{lead}, m.Build.Kinds)
	for _, b := range kinds {
		hot, wasted := 0, 0.0
		for _, k := range m.Build.Hotspots.Kinds {
			if k.Kind != b.Kind {
				continue
			}
			for _, h := range k.Repos {
				if h.Slow || h.FailingMore {
					hot++
					wasted += h.WastedSeconds
				}
			}
		}
		if hot == 0 {
			continue
		}
		n := gistFact("hotspots", UnitCount, f64(hot)).of(b.Kind)
		if b.WastedSeconds <= 0 {
			return gist(BlockBuildHotspots, GistNoFailedTime, n)
		}
		return gist(BlockBuildHotspots, GistDefault, n,
			gistFact("failed_time", UnitShare, new(min(wasted/b.WastedSeconds, 1))).of(b.Kind))
	}
	for _, b := range kinds {
		if c := kindChange(m, b.Kind); c.Compared > 0 {
			return gist(BlockBuildHotspots, GistNone, gistFact("compared", UnitCount, f64(c.Compared)).of(b.Kind))
		}
	}
	return gist(BlockBuildHotspots, GistNotCompared, gistFact("runs", UnitCount, f64(lead.Runs)).of(lead.Kind))
}

func deploysGist(d Delivery) Gist {
	fr := d.Frequency
	switch {
	case !fr.ArgoReporting:
		return gist(BlockDeploys, GistNotReporting)
	case fr.MaybeUnattributed:
		return gist(BlockDeploys, GistMaybeUnattributed,
			gistFact("unattributed", UnitCount, f64(fr.Unattributed)).of(d.ProductionStage))
	case fr.Syncs == 0 && fr.Finished > 0:
		return gist(BlockDeploys, GistNoneSucceeded)
	case fr.Syncs == 0:
		return gist(BlockDeploys, GistEmpty)
	}
	return gist(BlockDeploys, GistDefault, gistFact("deploys", UnitCount, f64(fr.Syncs)).of(d.ProductionStage),
		gistFact("releases", UnitCount, f64(fr.Releases)))
}

func mixGist(r Review) Gist {
	shares := []GistFact{}
	for _, s := range []struct {
		name string
		v    *float64
	}{{"feature", r.MixShare.Feature}, {"bugfix", r.MixShare.Bugfix}, {"hotfix", r.MixShare.Hotfix}, {"other", r.MixShare.Other}} {
		if s.v != nil && *s.v > 0 {
			shares = append(shares, gistFact("", UnitShare, s.v).of(s.name))
		}
	}
	if len(shares) == 0 {
		return gist(BlockMix, GistEmpty)
	}
	slices.SortStableFunc(shares, func(a, b GistFact) int { return cmp.Compare(*b.Value, *a.Value) })
	shares = shares[:min(len(shares), gistTop)]
	for i := range shares {
		shares[i].ID = "share_" + strconv.Itoa(i+1)
	}
	return gist(BlockMix, GistDefault, shares...)
}

func costsGist(c Costs) Gist {
	if len(c.Rows) == 0 {
		return gist(BlockCosts, GistEmpty)
	}
	total := gistFact("total", UnitUSD, new(c.Total))
	if c.MergedReviews == 0 {
		return gist(BlockCosts, GistNoMerged, total)
	}
	// Both without stage promotions, as Costs has them.
	return gist(BlockCosts, GistDefault, total, gistFact("per_pr", UnitUSD, new(c.Merged/float64(c.MergedReviews))))
}

// factsGist is how many rows the facts tables list without a search: the
// period's and, as they do, the running week's (ComputeFacts), counted off
// the two windows the page reads anyway. The tables read them as one: a run
// without a repository takes the one its pipeline's runs in either window
// have, a deploy without a project its App's as of now.
func factsGist(ds, running *dataset.Dataset, f filter) Gist {
	windows, end := []*dataset.Dataset{ds}, ds
	all := &dataset.Dataset{Runs: slices.Clone(ds.Runs)}
	if running != nil {
		windows, end = []*dataset.Dataset{ds.Classified(running.Apps), running}, running
		all.Runs = append(all.Runs, running.Runs...)
	}
	dataset.RunRepos(all)
	prs, runs, deploys := 0, 0, 0
	// A PR opened in the period and merged this week, or still open, is one
	// row.
	seen := map[string]bool{}
	count := func(key, project string, bot bool) {
		if !seen[key] {
			seen[key] = true
			if f.inKey(project) && !bot {
				prs++
			}
		}
	}
	for _, o := range end.OpenPRs {
		count(prKey(dataset.PR{Repo: o.Repo, PRID: o.PRID}), o.Project, o.Bot)
	}
	for _, w := range windows {
		for _, pr := range w.PRs {
			count(prKey(pr), pr.Project, pr.Bot)
		}
		for _, d := range w.Deploys {
			if f.in(d.Project) {
				deploys++
			}
		}
	}
	for _, r := range all.Runs {
		if f.in(r.Project) {
			runs++
		}
	}
	if prs+runs+deploys == 0 {
		return gist(BlockFacts, GistEmpty)
	}
	return gist(BlockFacts, GistDefault, gistFact("prs", UnitCount, f64(prs)), gistFact("runs", UnitCount, f64(runs)),
		gistFact("deploys", UnitCount, f64(deploys)))
}

// ---- Findings per block ----------------------------------------------------

// changeBlock is the block that shows a change's team number
// (Signal.Metric); build_success:<kind> aside.
var changeBlock = map[string]string{
	"deploy_frequency": BlockDeploys, "deploy_success": BlockDeploys, "lead_time": BlockFlow,
	"review_time": BlockReview, "within_day": BlockReview, "open_jammed": BlockOpenPRs, "wip_weeks": BlockOpenPRs,
	"merged_per_week": BlockThroughput, "batch_size": BlockThroughput,
}

// stateBlock is the block that shows what a state is about. Left out: the
// data-honesty states, no findings, and StateBotLoop: a bot's builds are in
// no block's numbers, so opening one would not show it.
var stateBlock = map[string]string{
	StateNoRelease: BlockRepos, StateReleaseDue: BlockRepos, StateNotOnProd: BlockRepos, StateSlowToProd: BlockRepos,
	StateMergePause: BlockThroughput, StateBigPRs: BlockThroughput,
	StateApprovedWaiting: BlockOpenPRs,
	StateFirstReviewWait: BlockReview, StateFastApproval: BlockReview, StateUnapproved: BlockReview,
	StateLateDecline: BlockReview,
	StateBranchLife:  BlockFlow, StateBranchOpen: BlockFlow, StateBranchSilent: BlockFlow,
	StateDeployFailing: BlockDeploys, StateDeployFailures: BlockDeploys,
	StateLongBuilds:   BlockBuildDuration,
	StateTrunkFailing: BlockBuildHotspots, StateBranchFailing: BlockBuildHotspots, StateFlakyBuilds: BlockBuildHotspots,
	StateReleaseFailing: BlockBuildHotspots,
}

// signalBlock is the block a finding points into: a red signal or a hint.
// Empty for a gain, a resolution, a gate, a question and what could not be
// judged, and where no block shows it.
func signalBlock(s Signal) string {
	if s.Tone != ToneAttention && s.Tone != ToneHint {
		return ""
	}
	switch s.Kind {
	case SignalPRJam:
		return BlockOpenPRs
	case SignalSlower, SignalFailingMore:
		return BlockBuildHotspots
	case SignalAgentWait:
		return BlockBuildAgents
	case SignalChange:
		// The kinds' success rates stand beside their durations.
		if strings.HasPrefix(deref(s.Metric), "build_success:") {
			return BlockBuildDuration
		}
		return changeBlock[deref(s.Metric)]
	case SignalState:
		if s.State != nil {
			return stateBlock[s.State.Key]
		}
	}
	return ""
}

// FindingBlocks are the blocks the findings among signals point into, each
// once, in the page's order; never nil.
func FindingBlocks(signals []Signal) []string {
	hit := map[string]bool{}
	for _, s := range signals {
		hit[signalBlock(s)] = true
	}
	out := []string{}
	for _, b := range gistBlocks {
		if hit[b] {
			out = append(out, b)
		}
	}
	return out
}
