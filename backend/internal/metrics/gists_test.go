package metrics

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/trick77/riptide/internal/dataset"
)

// brief is a gist as "key id[name]=value<prev:verdict ...", for a table to
// compare whole: the order of the facts is part of the contract.
func brief(g Gist) string {
	parts := []string{g.Key}
	for _, f := range g.Facts {
		s := f.ID
		if f.Name != "" {
			s += "[" + f.Name + "]"
		}
		if f.Value != nil {
			s += fmt.Sprintf("=%.4g", *f.Value)
		}
		if f.Prev != nil {
			s += fmt.Sprintf("<%.4g:%s", *f.Prev, f.Verdict)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

func expectGist(t *testing.T, name string, g Gist, block, want string) {
	t.Helper()
	if g.Facts == nil {
		t.Errorf("%s: facts are nil, want an array", name)
	}
	if got := brief(g); g.Block != block || got != want {
		t.Errorf("%s: %s %q, want %s %q", name, g.Block, got, block, want)
	}
}

// changed is a change with a previous value and a verdict.
func changed(prev float64, verdict string) Change { return Change{Prev: &prev, Verdict: verdict} }

var uncompared = Change{Verdict: ChangeNone}

func p50(v float64, n int) Spread { return Spread{N: n, P50: &v, P90: &v} }

func TestThroughputGist(t *testing.T) {
	for _, c := range []struct {
		name         string
		merged       int
		size         Spread
		cMerged, cSz Change
		want         string
	}{
		{"nothing merged", 0, Spread{}, uncompared, uncompared, "empty"},
		{"both compare", 42, p50(120, 40), changed(9, ChangeBetter), changed(100, ChangeWorse),
			"default merged=42<30:better batch_size=120<100:worse"},
		{"size does not compare", 42, p50(120, 4), changed(9, ChangeBetter), uncompared,
			"merged_compared merged=42<30:better batch_size=120"},
		{"nothing compares", 42, p50(120, 40), uncompared, uncompared, "no_previous merged=42 batch_size=120"},
		{"no size", 42, Spread{}, changed(9, ChangeSame), uncompared, "no_size merged=42<30:same"},
		{"no size, nothing compares", 3, Spread{}, uncompared, uncompared, "no_size_no_previous merged=3"},
	} {
		m, pm := Metrics{}, Metrics{Throughput: Throughput{Merged: 30}}
		m.Throughput.Merged, m.Throughput.BatchSize = c.merged, c.size
		m.Comparison.MergedPerWeek, m.Comparison.BatchSize = c.cMerged, c.cSz
		expectGist(t, c.name, throughputGist(m, pm), BlockThroughput, c.want)
	}
}

func TestReposGist(t *testing.T) {
	row := func(repo, group string, flags int) RepoRow {
		return RepoRow{Repo: repo, Group: group, Flags: make([]RepoFlag, flags)}
	}
	for _, c := range []struct {
		name string
		rows []RepoRow
		want string
	}{
		{"no repo", nil, "empty"},
		{"none flagged", []RepoRow{row("a/u", RepoGroupUnjudged, 0), row("a/r", RepoGroupRegular, 0)},
			"none_flagged repos=2 unjudged=1"},
		// b/never ranks above c without a flag: not named.
		{"flagged ones in rank order", []RepoRow{row("a/none", RepoGroupNone, 2), row("b/never", RepoGroupNever, 0),
			row("c/rare", RepoGroupRare, 1)}, "default repos=3 flagged=2 repo_1[a/none] repo_2[c/rare]"},
		{"top three", []RepoRow{row("a", RepoGroupNone, 1), row("b", RepoGroupNone, 1), row("c", RepoGroupNone, 1),
			row("d", RepoGroupNone, 1)}, "default repos=4 flagged=4 repo_1[a] repo_2[b] repo_3[c]"},
	} {
		expectGist(t, c.name, reposGist(RepoView{Rows: c.rows}), BlockRepos, c.want)
	}
}

func TestFlowGist(t *testing.T) {
	stage := func(key string, v float64, n int, hot bool) Stage {
		return Stage{Key: key, Spread: p50(v, n), LowSample: n < lowSample, Hot: hot}
	}
	chainWith := func(pre string, ss ...Stage) Chain { return Chain{PreEnvironment: &pre, Stages: ss} }
	lead := changed(500, ChangeWorse)
	prev := chainWith("intg", stage(StageCoding, 40, 12, true), stage(StageToProd, 200, 12, false))
	hot := chainWith("intg", stage(StageCoding, 50, 20, false), stage(StageToProd, 300, 20, true))
	for _, c := range []struct {
		name      string
		cur, prev Chain
		lead, rev Change
		lost      bool
		want      string
	}{
		{"no PR", Chain{Stages: []Stage{{Key: StageCoding}}}, Chain{}, uncompared, uncompared, false, "empty"},
		{"nothing on production", chainWith("intg", stage(StageCoding, 50, 20, false)), prev, lead, uncompared, false,
			"no_prod merged=7"},
		{"compared, no verdict", hot, prev, lead, uncompared, false, "default stage[to_prod]=300<200:none"},
		{"lead time does not compare", hot, prev, uncompared, uncompared, false, "no_previous stage[to_prod]=300 prs=20"},
		{"events lost", hot, prev, lead, uncompared, true, "no_previous stage[to_prod]=300 prs=20"},
		{"another stage before production", hot, chainWith("syst", prev.Stages...), lead, uncompared, false,
			"no_previous stage[to_prod]=300 prs=20"},
		{"few PRs", chainWith("intg", stage(StageToProd, 300, 9, true)), prev, lead, uncompared, false,
			"no_previous stage[to_prod]=300 prs=9"},
		{"few PRs before", hot, chainWith("intg", stage(StageToProd, 200, 9, true)), lead, uncompared, false,
			"no_previous stage[to_prod]=300 prs=20"},
		// The review stage is the review time: its own change.
		{"review stage", chainWith("intg", stage(StageReview, 90, 20, true)), prev, uncompared, changed(60, ChangeWorse),
			false, "default stage[review]=90<60:worse"},
	} {
		m, pm := Metrics{LeadChain: c.cur}, Metrics{LeadChain: c.prev}
		m.Throughput.Merged = 7
		m.Comparison.LeadTime, m.Comparison.ReviewTime = c.lead, c.rev
		expectGist(t, c.name, flowGist(m, pm, c.lost), BlockFlow, c.want)
	}
}

func TestReviewGist(t *testing.T) {
	for _, c := range []struct {
		name string
		r    Spread
		c    Change
		want string
	}{
		{"no review", Spread{}, uncompared, "empty"},
		{"compared", p50(7200, 30), changed(3600, ChangeWorse), "default review_time=7200<3600:worse"},
		{"no previous", p50(7200, 3), uncompared, "no_previous review_time=7200 prs=3"},
	} {
		m := Metrics{Review: Review{Review: c.r}}
		m.Comparison.ReviewTime = c.c
		expectGist(t, c.name, reviewGist(m), BlockReview, c.want)
	}
}

func TestOpenPRsGist(t *testing.T) {
	for _, c := range []struct {
		name       string
		open, long int
		want       string
	}{
		{"none open", 0, 0, "empty"},
		{"none long", 5, 0, "none_long open=5 long_days=7"},
		{"some long", 12, 4, "default open=12 long=4 long_days=7"},
	} {
		expectGist(t, c.name, openPRsGist(OpenPRs{Open: c.open, Long: c.long, LongDays: OpenLongDays}), BlockOpenPRs, c.want)
	}
}

func TestLeadKind(t *testing.T) {
	kinds := func(ks ...string) (out []BuildStats) {
		for _, k := range ks {
			out = append(out, BuildStats{Kind: k})
		}
		return out
	}
	hint := &FeatureHint{Runs: 3}
	for _, c := range []struct {
		b    Build
		want string
	}{
		{Build{Kinds: kinds(KindFeature, KindMain, KindOther)}, KindFeature},
		{Build{Kinds: kinds(KindFeature, KindOther), FeatureHint: hint}, KindFeature},
		{Build{Kinds: kinds(KindMain, KindOther), FeatureHint: hint}, KindOther},
		{Build{Kinds: kinds(KindMain, KindOther)}, KindMain},
	} {
		if got, ok := leadKind(c.b); !ok || got.Kind != c.want {
			t.Errorf("lead kind of %+v = %q, want %q", c.b.Kinds, got.Kind, c.want)
		}
	}
	if _, ok := leadKind(Build{}); ok {
		t.Error("a lead kind without a run")
	}
}

func TestBuildDurationGist(t *testing.T) {
	slowest := []RepoHotspot{{Repo: "a/slow", Duration: p50(1500, 5)}, {Repo: "a/fast", Duration: p50(300, 5)}}
	for _, c := range []struct {
		name     string
		kinds    []BuildStats
		slowest  []RepoHotspot
		compared int
		want     string
	}{
		{"no run", nil, nil, 0, "empty"},
		{"no green run", []BuildStats{{Kind: KindMain, Runs: 4}}, nil, 0, "no_duration runs[main]=4"},
		// Never main's number beside feature's.
		{"compared", []BuildStats{{Kind: KindFeature, Duration: p50(600, 50)}, {Kind: KindMain, Duration: p50(900, 50)}},
			slowest, 8, "default duration[feature]=600 slowest[a/slow]=1500 slower=2 compared=8"},
		{"no repo compares", []BuildStats{{Kind: KindFeature, Duration: p50(600, 50)}}, slowest, 0,
			"no_previous duration[feature]=600 slowest[a/slow]=1500"},
		{"no repo to rank", []BuildStats{{Kind: KindFeature, Duration: p50(600, 2)}}, nil, 0,
			"no_slowest duration[feature]=600 runs=2"},
	} {
		m := Metrics{Build: Build{Kinds: c.kinds}}
		for _, k := range c.kinds {
			m.Build.Hotspots.Kinds = append(m.Build.Hotspots.Kinds, KindHotspots{Kind: k.Kind, Slowest: c.slowest})
			m.Comparison.Build = append(m.Comparison.Build, KindChange{Kind: k.Kind, Slower: 2, Compared: c.compared})
		}
		expectGist(t, c.name, buildDurationGist(m), BlockBuildDuration, c.want)
	}
}

func TestBuildAgentsGist(t *testing.T) {
	kind := func(k string, wait float64, n int) BuildStats {
		b := BuildStats{Kind: k, Duration: p50(400, 50)}
		if n > 0 {
			b.Waiting = p50(wait, n)
		}
		return b
	}
	long := []BuildStats{kind(KindFeature, 20, 30), kind(KindMain, 200, 30)}
	for _, c := range []struct {
		name   string
		kinds  []BuildStats
		silent bool
		want   string
	}{
		{"no run", nil, false, "empty"},
		{"no agent reported", []BuildStats{kind(KindFeature, 0, 0)}, false, "empty"},
		{"short", []BuildStats{kind(KindFeature, 20, 30)}, false, "default wait[feature]=20 duration[feature]=400 runs=30"},
		{"another kind reports", []BuildStats{kind(KindFeature, 0, 0), kind(KindMain, 20, 30)}, false,
			"default wait[main]=20 duration[main]=400 runs=30"},
		{"the rule fires outside the lead kind", long, false, "long_wait wait[main]=200 duration[main]=400 runs=30"},
		// Half a short build is no capacity problem, nor are nine runs a sample.
		{"few runs", []BuildStats{kind(KindFeature, 200, 9)}, false, "default wait[feature]=200 duration[feature]=400 runs=9"},
		// The assessment raises nothing on a silent source.
		{"a silent CI", long, true, "default wait[feature]=20 duration[feature]=400 runs=30"},
	} {
		expectGist(t, c.name, buildAgentsGist(Build{Kinds: c.kinds}, c.silent), BlockBuildAgents, c.want)
	}
}

func TestBuildHotspotsGist(t *testing.T) {
	type kind struct {
		kind     string
		wasted   float64
		compared int
		repos    []RepoHotspot
	}
	slow, failing := RepoHotspot{Slow: true, WastedSeconds: 100}, RepoHotspot{FailingMore: true, WastedSeconds: 200}
	fine := RepoHotspot{WastedSeconds: 100}
	for _, c := range []struct {
		name  string
		kinds []kind
		want  string
	}{
		{"no run", nil, "empty"},
		{"a share of the kind's own time", []kind{{KindFeature, 400, 3, []RepoHotspot{failing, slow, fine}},
			{KindMain, 900, 3, []RepoHotspot{failing}}}, "default hotspots[feature]=2 failed_time[feature]=0.75"},
		// Flagged both ways, one repo.
		{"one repo, two flags", []kind{{KindMain, 200, 1, []RepoHotspot{{Slow: true, FailingMore: true, WastedSeconds: 100}}}},
			"default hotspots[main]=1 failed_time[main]=0.5"},
		{"outside the lead kind", []kind{{KindFeature, 400, 3, []RepoHotspot{fine}}, {KindMain, 200, 3, []RepoHotspot{failing}}},
			"default hotspots[main]=1 failed_time[main]=1"},
		{"slow, nothing failed", []kind{{KindFeature, 0, 3, []RepoHotspot{{Slow: true}}}}, "no_failed_time hotspots[feature]=1"},
		{"none", []kind{{KindFeature, 400, 3, []RepoHotspot{fine}}}, "none compared[feature]=3"},
		{"nothing compared", []kind{{KindFeature, 400, 0, []RepoHotspot{fine}}}, "not_compared runs[feature]=9"},
	} {
		var m Metrics
		for _, k := range c.kinds {
			m.Build.Kinds = append(m.Build.Kinds, BuildStats{Kind: k.kind, Runs: 9, WastedSeconds: k.wasted})
			m.Build.Hotspots.Kinds = append(m.Build.Hotspots.Kinds, KindHotspots{Kind: k.kind, Repos: k.repos})
			m.Comparison.Build = append(m.Comparison.Build, KindChange{Kind: k.kind, Compared: k.compared})
		}
		expectGist(t, c.name, buildHotspotsGist(m), BlockBuildHotspots, c.want)
	}
}

func TestDeploysGist(t *testing.T) {
	for _, c := range []struct {
		name string
		f    DeployFrequency
		want string
	}{
		{"Argo CD not reporting", DeployFrequency{}, "not_reporting"},
		{"no deploy", DeployFrequency{ArgoReporting: true}, "empty"},
		{"every deploy failed", DeployFrequency{ArgoReporting: true, Failed: 3, Finished: 3}, "none_succeeded"},
		{"maybe the product's", DeployFrequency{ArgoReporting: true, MaybeUnattributed: true, Unattributed: 3},
			"maybe_unattributed unattributed[prod]=3"},
		{"deploys", DeployFrequency{ArgoReporting: true, Syncs: 31, Releases: 12}, "default deploys[prod]=31 releases=12"},
	} {
		expectGist(t, c.name, deploysGist(Delivery{ProductionStage: "prod", Frequency: c.f}), BlockDeploys, c.want)
	}
}

func TestMixGist(t *testing.T) {
	for _, c := range []struct {
		name string
		mix  MixShare
		want string
	}{
		{"nothing merged", MixShare{}, "empty"},
		{"largest first, none at 0", MixShare{Feature: new(0.3), Bugfix: new(0.0), Hotfix: new(0.0), Other: new(0.7)},
			"default share_1[other]=0.7 share_2[feature]=0.3"},
		{"the top three", MixShare{Feature: new(0.4), Bugfix: new(0.3), Hotfix: new(0.1), Other: new(0.2)},
			"default share_1[feature]=0.4 share_2[bugfix]=0.3 share_3[other]=0.2"},
	} {
		expectGist(t, c.name, mixGist(Review{MixShare: c.mix}), BlockMix, c.want)
	}
}

func TestCostsGist(t *testing.T) {
	rows := []CostRow{{Label: "kasse", Value: 5}}
	for _, c := range []struct {
		name string
		c    Costs
		want string
	}{
		{"no review", Costs{Rows: []CostRow{}}, "empty"},
		{"nothing merged", Costs{Rows: rows, Total: 5}, "no_merged total=5"},
		{"per merged PR", Costs{Rows: rows, Total: 5, Merged: 4, MergedReviews: 8}, "default total=5 per_pr=0.5"},
	} {
		expectGist(t, c.name, costsGist(c.c), BlockCosts, c.want)
	}
}

// The facts gist counts what the facts tables list: the same rows, read as
// one window there and as two here.
func TestFactsGistCountsTheTables(t *testing.T) {
	id := func(id int64, mod ...func(*dataset.PR)) dataset.PR {
		return pr(append([]func(*dataset.PR){func(p *dataset.PR) { p.PRID = id }}, mod...)...)
	}
	open := func(id int64, bot bool) dataset.OpenPR {
		return dataset.OpenPR{Repo: "kasse/kasse-api", Project: "kasse", PRID: id, OpenedAt: ago(9), LastEventAt: ago(1), Bot: bot}
	}
	portal := func(p *dataset.PR) { p.Repo, p.Project = "portal/portal-web", "portal" }
	period := data(func(ds *dataset.Dataset) {
		// 2 is merged this week, 3 still open: a row each.
		ds.PRs = []dataset.PR{id(1), id(2), id(3), id(4, func(p *dataset.PR) { p.Bot = true }), id(1, portal)}
		ds.OpenPRs = []dataset.OpenPR{open(2, false)}
		ds.Runs = []dataset.Run{run(), run(func(r *dataset.Run) { r.Project = s("portal") })}
		ds.Deploys = []dataset.Deploy{deploy()}
	})
	week := data(func(ds *dataset.Dataset) {
		ds.PRs = []dataset.PR{id(2), id(5)}
		ds.OpenPRs = []dataset.OpenPR{open(3, false), open(6, false), open(7, true)}
		ds.Runs = []dataset.Run{run()}
		ds.Deploys = []dataset.Deploy{deploy(), deploy(func(d *dataset.Deploy) { d.Project = nil })}
	})
	both := data(func(ds *dataset.Dataset) {
		ds.PRs = append(slices.Clone(period.PRs[:1]), slices.Concat(period.PRs[2:], week.PRs)...)
		ds.OpenPRs = week.OpenPRs
		ds.Runs, ds.Deploys = slices.Concat(period.Runs, week.Runs), slices.Concat(period.Deploys, week.Deploys)
	})
	for _, product := range []string{"", "kasse", "portal"} {
		f := ComputeFacts(both, Params{Period: p4(), Product: product}, "")
		want := fmt.Sprintf("default prs=%d runs=%d deploys=%d", f.PRs.Count, f.Runs.Count, f.Deploys.Count)
		expectGist(t, "product "+product, factsGist(period, week, filter{product: product}), BlockFacts, want)
	}
	expectGist(t, "team", factsGist(period, week, filter{}), BlockFacts, "default prs=6 runs=3 deploys=3")
	// Only the period's run names this week's repository, only this week's
	// deploy the period's project.
	unnamed := data(func(ds *dataset.Dataset) {
		ds.Runs = []dataset.Run{run(func(r *dataset.Run) { r.RunID, r.Repo, r.Project = "77", nil, nil })}
		ds.Apps = []dataset.App{{Name: "lager-prod", Project: s("kasse")}}
	})
	before := data(func(ds *dataset.Dataset) {
		ds.Runs = []dataset.Run{run()}
		ds.Deploys = []dataset.Deploy{deploy(func(d *dataset.Deploy) { d.App, d.Project = "lager-prod", nil })}
	})
	expectGist(t, "named across the windows", factsGist(before, unnamed, filter{product: "kasse"}), BlockFacts,
		"default prs=0 runs=2 deploys=1")
	expectGist(t, "no running week", factsGist(period, nil, filter{product: "kasse"}), BlockFacts,
		"default prs=3 runs=1 deploys=1")
	expectGist(t, "nothing", factsGist(data(), data(), filter{}), BlockFacts, "empty")
}

// One gist per block in the page's order, whatever the data; no data is
// every block's empty key, or the one saying its source does not report.
func TestComputeGists(t *testing.T) {
	blocks := func(gs []Gist) (out []string) {
		for _, g := range gs {
			out = append(out, g.Block)
		}
		return out
	}
	ds := prData()
	if got := blocks(Compute(ds, noPrevious(ds), nil, all()).Gists); !slices.Equal(got, gistBlocks) {
		t.Errorf("blocks = %v, want %v", got, gistBlocks)
	}
	bySource := []string{BlockThroughput, BlockOpenPRs, BlockBuildDuration, BlockBuildAgents, BlockBuildHotspots, BlockDeploys, BlockMix}
	for _, c := range []struct {
		name      string
		start     *time.Time
		reporting bool
	}{{"never reported", nil, false}, {"reported after the end", new(all().Period.To.Add(time.Hour)), false},
		{"reporting, no data", agoP(200), true}} {
		none := data(func(ds *dataset.Dataset) {
			ds.Meta.DataStart = dataset.SourceTimes{Bitbucket: c.start, Pipeline: c.start, ArgoCD: c.start}
			ds.Meta.BuildDataFrom = c.start
		})
		m := Compute(none, noPrevious(none), nil, all())
		if got := blocks(m.Gists); !slices.Equal(got, gistBlocks) {
			t.Errorf("%s: blocks = %v", c.name, got)
		}
		for _, g := range m.Gists {
			want := GistEmpty
			if !c.reporting && slices.Contains(bySource, g.Block) {
				want = GistNotReporting
			}
			expectGist(t, c.name, g, g.Block, want)
		}
	}
}

// Two whole periods through Compute: the counts beside each other are the
// sections' own.
func TestComputeGistsAgainstThePreviousPeriod(t *testing.T) {
	p := closedParams()
	merged := func(per Period, count int, lines int64) []dataset.PR {
		var out []dataset.PR
		for i := range count {
			at := per.From.Add(time.Duration(24+i) * time.Hour)
			out = append(out, pr(func(x *dataset.PR) {
				x.PRID, x.LinesAdded, x.LinesRemoved = int64(i+1), n(lines), n(0)
				x.MergedAt, x.TrunkAt, x.OpenedAt, x.ReadyAt = &at, &at, new(at.Add(-4*time.Hour)), new(at.Add(-4*time.Hour))
				x.ApprovedAt, x.FirstReviewAt, x.FirstCommitAt = new(at.Add(-2*time.Hour)), nil, new(at.Add(-5*time.Hour))
			}))
		}
		return out
	}
	old := agoP(300)
	ds := data(func(ds *dataset.Dataset) {
		ds.Meta.DataStart = dataset.SourceTimes{Bitbucket: old, Pipeline: old, ArgoCD: old, Noergler: old}
		ds.PRs = merged(p.Period, 20, 100)
	})
	prev := &dataset.Dataset{Meta: ds.Meta, PRs: merged(p.Previous, 10, 200)}
	m := Compute(ds, prev, nil, p)
	by := map[string]Gist{}
	for _, g := range m.Gists {
		by[g.Block] = g
	}
	expectGist(t, "throughput", by[BlockThroughput], BlockThroughput,
		"default merged=20<10:better batch_size=100<200:better")
	expectGist(t, "review", by[BlockReview], BlockReview, "default review_time=7200<7200:same")
	expectGist(t, "flow", by[BlockFlow], BlockFlow, "no_prod merged=20")
	expectGist(t, "mix", by[BlockMix], BlockMix, "default share_1[feature]=1")
}

func TestSignalBlock(t *testing.T) {
	change := func(metric string) Signal { return Signal{Kind: SignalChange, Tone: ToneAttention, Metric: &metric} }
	for _, c := range []struct {
		s    Signal
		want string
	}{
		{Signal{Kind: SignalPRJam, Tone: ToneHint}, BlockOpenPRs},
		{Signal{Kind: SignalSlower, Tone: ToneAttention}, BlockBuildHotspots},
		{Signal{Kind: SignalFailingMore, Tone: ToneAttention}, BlockBuildHotspots},
		{Signal{Kind: SignalAgentWait, Tone: ToneHint}, BlockBuildAgents},
		{change("build_success:main"), BlockBuildDuration},
		{change("lead_time"), BlockFlow},
		{Signal{Kind: SignalState, Tone: ToneAttention, State: &StateCard{Key: StateNoRelease}}, BlockRepos},
		{Signal{Kind: SignalState, Tone: ToneHint, State: &StateCard{Key: StateBotLoop}}, ""},
		// No finding: a gain, a resolution, a gate, a question, data honesty.
		{Signal{Kind: SignalChange, Tone: ToneGood, Metric: s("lead_time")}, ""},
		{Signal{Kind: SignalResolved, Tone: ToneGood}, ""},
		{Signal{Kind: SignalDataGap, Tone: ToneGate}, ""},
		{Signal{Kind: SignalQuestion, Tone: ToneTalk, Metric: s("open_prs")}, ""},
		{Signal{Kind: SignalState, Tone: ToneLimit, State: &StateCard{Key: StateUntraced}}, ""},
	} {
		if got := signalBlock(c.s); got != c.want {
			t.Errorf("block of %s %s = %q, want %q", c.s.Kind, c.s.Tone, got, c.want)
		}
	}
	// A team number or a state added later needs its block, or a word here.
	for metric := range teamMetrics {
		if changeBlock[metric] == "" {
			t.Errorf("no block for a change of %s", metric)
		}
	}
	blockless := []string{StateBotLoop, StateUntraced, StateUnattributed, StateNoProdStage, StateBuildsSilent}
	for _, r := range (&assessor{}).rules() {
		for _, key := range r.keys {
			if (stateBlock[key] == "") != slices.Contains(blockless, key) {
				t.Errorf("block of state %s = %q", key, stateBlock[key])
			}
		}
	}
	got := FindingBlocks([]Signal{change("deploy_success"), {Kind: SignalPRJam, Tone: ToneHint}, change("deploy_frequency"),
		{Kind: SignalDataGap, Tone: ToneGate}})
	if !slices.Equal(got, []string{BlockOpenPRs, BlockDeploys}) {
		t.Errorf("finding blocks = %v", got)
	}
	if got := FindingBlocks(nil); got == nil || len(got) != 0 {
		t.Errorf("no finding = %v, want an empty array", got)
	}
}
