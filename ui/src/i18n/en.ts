// English UI catalog, the source of truth for the shape: de.ts must mirror it
// (`satisfies Catalog`), so a key added here and forgotten there fails the
// build. Grouped by section. Numbers arrive formatted (format.ts, de-CH in
// both languages): a catalog never formats.
//
// One word per thing, as docs/metrics.md "Words on the page" lists them.
// DORA, SPACE, DevEx, Core 4 and Flow terms are the frameworks' own English
// names in both languages, and only as a tile's small reference line or in
// the frameworks map, never as a title. Pill words start with a capital in
// both.
//
// The words the facts search matches (PR states, deploy classes, change
// types) live in terms.json: the backend's search keeps a copy of them
// (prStateTerm, deployTerm, changeTypeTerm in internal/metrics/facts.go),
// and TestSearchTermsMatchTheUI fails when the two drift.
import terms from "./terms.json";

export const en = {
  lang: {
    code: "EN",
    switch: "Language: English. Switch to German",
  },
  nav: {
    label: "Sections",
    fluss: "Flow",
    build: "Build",
    deploys: "Deploys",
    arbeitsmix: "Work mix",
    kosten: "Costs",
    daten: "Data",
    frameworks: "Frameworks",
    einschaetzung: "Assessment",
    ausliefern: "Rollout",
    review: "Review",
    more: "More",
    view: "{{product}} · {{span}}",
  },
  trends: {
    title: "Merged PRs and PR size per week",
    sub: "People's PRs only, no bots. {{span}}: the previous period, the period and the week running now.",
    merged: "Merged PRs per week",
    mergedUnit: "per week in the period",
    batch: "PR size per week, typical",
    batchUnit: "changed lines per PR, typical",
    releases: "Releases to {{prod}} per week",
    before: "{{unit}}, before {{v}}",
    previous: "Previous period",
    period: "Period",
    running: "running week, so far",
    legendPrevious: "Previous period, {{span}}",
    legendWeek: "per week",
    legendRunning: "running week, not over yet",
    gap: {
      no_data: "no data: the source sent nothing yet back then",
      silent: "no data: the source has sent nothing since",
      lost: "data lost: Bitbucket sent no data",
      none: "no PR with a known size",
    },
  },
  repos: {
    head: "Per repo",
    headText:
      "Each repo is judged on its own, never averaged with others. A click on a row shows the repo's PRs in the data below.",
    title: "Repos, what stands out first",
    sub: "The bars show releases per week, {{span}}; the previous period is shaded.",
    col: {
      repo: "Repo",
      stand: "Stands out",
      releases: "How often to {{prod}}",
      toProd: "From merge to {{prod}}, typical",
      merged: "Merged PRs per week",
      batch: "PR size, typical",
    },
    group: {
      none: "Project without a release for more than {{breach}} days",
      never: "No {{prod}} release yet",
      rare: "The project's last release {{from}}–{{breach}} days ago",
      unjudged: "Cannot be judged",
      regular: "Project with a release within the last {{hint}} days",
      library: "Libraries",
      idle: "No activity",
    },
    groupSub: {
      none: "though it was worked on",
      never: "As far as the data goes, the project never reached {{prod}}",
      unjudged:
        "the data does not show whether and when the repo is rolled out",
      library: "never rolled out themselves, so no release is missing here",
      idle: "no merged PR since the project's last release and none in {{breach}} days",
    },
    flag: {
      no_release_one: "no release for {{lower}}{{count, num}} day",
      no_release_other: "no release for {{lower}}{{count, num}} days",
      release_due_one: "last release {{lower}}{{count, num}} day ago",
      release_due_other: "last release {{lower}}{{count, num}} days ago",
      not_on_prod_one: "oldest PR not on {{prod}} for {{count, num}} day",
      not_on_prod_other: "oldest PR not on {{prod}} for {{count, num}} days",
      slow_to_prod: "typically {{wait}} to {{prod}}",
      first_review_wait: "typically {{wait}} to the first review",
      lowerBound: "at least ",
    },
    reason: {
      not_reporting: "Argo CD sends no data",
      argocd_silent: "Argo CD sends no data any more",
      bitbucket_silent: "Bitbucket sends no data any more",
      no_prod_stage: "Argo CD sends no data for the stage {{prod}}",
      infra: "infrastructure Apps only",
      untraced: "no App known to roll it out",
    },
    pill: {
      library: "Library",
      idle: "no activity",
    },
    rel: {
      none: "none in the period",
      perWeek: "{{n}} per week",
      inWeeks_one: "{{count, num}} release in {{weeks}}",
      inWeeks_other: "{{count, num}} releases in {{weeks}}",
      weeks_one: "{{count, num}} week",
      weeks_other: "{{count, num}} weeks",
      never: "no {{prod}} release of the project yet",
      last_one: "project: last one {{count, num}} day ago",
      last_other: "project: last one {{count, num}} days ago",
      lastLower_one: "project: last one at least {{count, num}} day ago",
      lastLower_other: "project: last one at least {{count, num}} days ago",
    },
    lying: "no PR on {{prod}}",
    thinCell_one: "too few ({{count, num}} PR)",
    thinCell_other: "too few ({{count, num}} PRs)",
    notYet_one: "{{count, num}} PR not on {{prod}} yet",
    notYet_other: "{{count, num}} PRs not on {{prod}} yet",
    rowTitle: "Show the PRs of {{repo}} in the data",
    mergedAria: "Merged PRs per week in {{repo}}",
    restOf_one: "and {{count, num}} more repo of this group:",
    restOf_other: "and {{count, num}} more repos of this group:",
    andMore: "and {{n, num}} more",
    all: "show all {{n, num}}",
    less: "show the first {{n, num}} only",
    countAll_one: "{{count, num}} repo.",
    countAll_other: "{{count, num}} repos.",
    countOpen: "{{n, num}} of {{total, num}} repos shown.",
    order:
      "Order: first the repos whose project has had no release for more than {{breach}} days, then those whose project never reached {{prod}}, those whose project released {{from}}–{{breach}} days ago, those that cannot be judged and the rest (those breaking the agreement on the time to {{prod}} first); last the libraries and repos without activity.",
    unit: {
      perWeek: "{{n}} per week",
      lines_one: "{{count, num}} line",
      lines_other: "{{count, num}} lines",
    },
    stripAria_one:
      "{{label}}: one dot per repo, {{count, num}} repo. The arrow keys move between repos, Enter shows its PRs.",
    stripAria_other:
      "{{label}}: one dot per repo, {{count, num}} repos. The arrow keys move between repos, Enter shows its PRs.",
    verdict: {
      breach: "agreement broken",
      hint: "hint",
      within: "within the agreement",
      neutral: "",
    },
    typicalMark: "typical",
    same_one: "{{count, num}} repo: {{value}}",
    same_other: "All {{count, num}} repos: {{value}}",
    apartLine_one: "{{count, num}} repo rolled out nothing in the period.",
    apartLine_other: "{{count, num}} repos rolled out nothing in the period.",
    typical_one: "The typical repo: {{value}}, of {{count, num}} repo",
    typical_other: "The typical repo: {{value}}, of {{count, num}} repos",
    apart: {
      releases: "no release in the period",
      to_prod: "no PR rolled out",
    },
    n: {
      releases_one: "{{count, num}} release in the period",
      releases_other: "{{count, num}} releases in the period",
      to_prod_one: "{{count, num}} PR",
      to_prod_other: "{{count, num}} PRs",
      merged_one: "{{count, num}} merged PR",
      merged_other: "{{count, num}} merged PRs",
      batch_one: "{{count, num}} PR with a known size",
      batch_other: "{{count, num}} PRs with a known size",
      pickup_one: "{{count, num}} PR",
      pickup_other: "{{count, num}} PRs",
      build_duration_one: "{{count, num}} successful build",
      build_duration_other: "{{count, num}} successful builds",
      build_success_one: "{{count, num}} build",
      build_success_other: "{{count, num}} builds",
    },
    cases: {
      releases: "releases",
      to_prod: "PRs",
      merged: "merged PRs",
      batch: "PRs with a known size",
      pickup: "PRs",
      build_duration: "builds",
      build_success: "builds",
    },
    note: {
      dominant: "{{repo}} alone brings {{share}} of all the team's {{cases}}.",
      far_one:
        "{{count, num}} of {{of, num}} repos is close to the typical repo",
      far_other:
        "{{count, num}} of {{of, num}} repos are close to the typical repo",
      above: "{{count, num}} far above",
      below: "{{count, num}} far below",
      pooled:
        "The team's number puts all {{cases}} in one pot: repos with many of them decide it. The typical repo is at {{value}}.",
      pooledAdded:
        "The team's number adds all repos up; the typical repo alone comes to {{value}}.",
    },
    thin_one: "{{count, num}} repo with too few {{cases}} for a typical value",
    thin_other:
      "{{count, num}} repos with too few {{cases}} for a typical value",
    strip: {
      releases: "Per repo: releases to {{prod}} per week",
      toProd: "Per repo: from merge to {{prod}}, typical",
      merged: "Per repo: merged PRs per week",
      batch: "Per repo: PR size, typical",
      pickup: "Per repo: wait for the first review, typical",
      buildSuccess: "Per repo: share of successful builds",
      buildDuration: "Per repo: a successful build's duration, typical",
    },
  },
  common: {
    cw: "CW {{kw}}",
    cwSpan: "CW {{from}}–{{to}}",
    cwSpanYears: "CW {{from}}/{{fromYear}}–CW {{to}}/{{toYear}}",
    hours: "{{n}} h",
    nOf: "{{n, num}} of {{total, num}}",
    nPRs_one: "{{count, num}} PR",
    nPRs_other: "{{count, num}} PRs",
    lever: "What moves the number",
    typical: "{{unit}}, typical",
    slowest: "the slowest 10 %: over {{p90}}",
    lowSample: "not very reliable",
    noMergedPRs: "No merged PRs in the period.",
    shorterBetter: "shorter is better",
    ownHistory: "Compare each number only with the team's own history.",
    noDirection: "no target",
    withoutBots: "without bots",
    withoutGitOps: "without GitOps repos",
    // Counted nouns, for sentences that hold more than one count.
    releases_one: "{{count, num}} release",
    releases_other: "{{count, num}} releases",
    resyncs_one: "{{count, num}} deploy without a new version",
    resyncs_other: "{{count, num}} deploys without a new version",
    firstDeploys_one: "{{count, num}} first deploy",
    firstDeploys_other: "{{count, num}} first deploys",
    revisions_one: "{{count, num}} change in the GitOps repo",
    revisions_other: "{{count, num}} changes in the GitOps repo",
  },
  units: {
    s: "{{n}} s",
    min: "{{n}} min",
    h: "{{n}} h",
    days: "{{n}} days",
  },
  page: {
    team: "Team",
    print: "Print / PDF",
    title: "Engineering metrics",
    teamAll: "Team {{team}}",
    teamProduct: "Team {{team}}, project {{product}}",
    inWeeks: "in {{span}}",
    scope: "{{start}} to {{end}}, compared with the {{weeks}} weeks before",
    scopeAlone: "{{start}} to {{end}}",
    dataHead: "Data as of, and this week so far",
    compared: "Compared period",
    running:
      "This week, CW {{kw}}, so far: {{releases}}, {{merged}}, {{runs}}. It counts in no number on this page; only the open PRs show the state of now.",
    runningReleases_one: "{{count, num}} release",
    runningReleases_other: "{{count, num}} releases",
    runningMerged_one: "{{count, num}} merged PR",
    runningMerged_other: "{{count, num}} merged PRs",
    runningRuns_one: "{{count, num}} build",
    runningRuns_other: "{{count, num}} builds",
    runningView: "View →",
    source: "since {{since}}, latest {{at}}",
    sourceNone: "no data",
    repoStarts: "noergler per repo",
    repoStart: "{{repo}}: since {{date}}",
    repoNever: "{{repo}}: no data",
    lost: "{{source}} sent no data from {{from}} to {{to}} while builds ran: events were lost.",
    lostOngoing:
      "{{source}} has sent no data since {{from}} while builds run: events are being lost.",
    filter: "Filter",
    period: "Period",
    weeks: "{{n}} weeks",
    product: "Project",
    allProducts: "All projects",
    holds: "Repos and apps of {{product}}",
    repos_one: "{{count, num}} repo",
    repos_other: "{{count, num}} repos",
    reposHead: "Repos",
    appsHead: "Argo CD apps",
    none: "none",
    loadFailed: "Could not load the data: {{msg}}",
    noTeam: "No team is configured.",
    loading: "Loading",
  },
  compare: {
    better: "Better",
    worse: "Worse",
    same: "Unchanged",
    none: "no comparison",
    low_sample:
      "No comparison: too little data in the period or the previous period.",
    source_started:
      "No comparison: {{source}} has only sent data since {{date}}.",
    lost: "No comparison: Bitbucket sent no data from {{from}} to {{to}}.",
    lostOngoing: "No comparison: Bitbucket has sent no data since {{from}}.",
    first_deploys:
      "No comparison: first deploys outnumber releases in the period or the previous period.",
    incomplete:
      "No comparison: the data of the period and the previous period are not equally complete.",
    no_value: "No comparison: the period or the previous period has no value.",
    not_reporting: "No comparison: {{source}} sends no data for the team yet.",
    previous: "Previous period",
    now: "now",
    before: "before {{v}}",
    undirected: "no verdict: here neither more nor less is better",
  },
  strip: {
    title: "Compared with the previous period",
    text: "Worse to the left, better to the right. The longer the bar, the bigger the change; at halving or doubling it is full. Numbers without a target are left out: for them neither more nor less is better.",
    aria: "Each number compared with the previous period",
    reason: {
      low_sample: "too little data",
      source_started: "source only recently",
      lost: "data lost",
      first_deploys: "first deploys outnumber",
      incomplete: "data has gaps",
      no_value: "no value",
      not_reporting: "{{source}} sends no data",
    },
    buildSuccess: "Successful builds, {{kind}}",
  },
  tile: {
    details: "Details and derivation",
  },
  fold: {
    open: "open",
    close: "close",
    // The sections' folds are named by nav, the comparison's by strip.title.
    name: {
      throughput: "Merged PRs",
      ridge: "Spread of the time",
      review: "Review",
      open_prs: "Open PRs",
      build_duration: "Duration and success",
      build_agents: "Waiting for build agents",
      build_hotspots: "Hotspots",
      ci_hours: "CI hours",
      outliers: "Stuck builds",
    },
  },
  more: {
    title: "More sections",
    lead: "Each section first says what it shows. Open is what a finding points to.",
  },
  // One sentence per block and key of the backend's gists. [[id]] is the
  // fact's previous value; n words a count with its noun.
  gist: {
    n: {
      merged_one: "{{n}} PR",
      merged_other: "{{n}} PRs",
      batch_size_one: "{{n}} changed line",
      batch_size_other: "{{n}} changed lines",
      repos_one: "{{n}} repo",
      repos_other: "{{n}} repos",
      prs_one: "{{n}} PR",
      prs_other: "{{n}} PRs",
      open_one: "{{n}} PR",
      open_other: "{{n}} PRs",
      long_days_one: "{{n}} day",
      long_days_other: "{{n}} days",
      compared_one: "{{n}} repo",
      compared_other: "{{n}} repos",
      hotspots_one: "{{n}} repo",
      hotspots_other: "{{n}} repos",
      runs_one: "{{n}} build",
      runs_other: "{{n}} builds",
      deploys_one: "{{n}} deploy",
      deploys_other: "{{n}} deploys",
      unattributed_one: "{{n}} deploy",
      unattributed_other: "{{n}} deploys",
    },
    throughput: {
      default:
        "{{merged}} merged[[merged]], typically {{batch_size}} per PR[[batch_size]].",
      merged_compared:
        "{{merged}} merged[[merged]], typically {{batch_size}} per PR.",
      no_previous: "{{merged}} merged, typically {{batch_size}} per PR.",
      no_size: "{{merged}} merged[[merged]], no PR size known.",
      no_size_no_previous: "{{merged}} merged, no PR size known.",
      not_reporting: "Bitbucket sends no data for the team.",
      empty: "No PR was merged in the period.",
    },
    repos: {
      default:
        "{{repos}}, {{flagged}} of them standing out, among them {{repo_list}}.",
      none_flagged:
        "{{repos}}, 0 of them standing out, {{unjudged}} cannot be judged.",
      empty: "No repos in the period.",
    },
    flow: {
      default:
        "Most of the time is in “{{stage_name}}”: typically {{stage}}[[stage]].",
      no_previous:
        "Most of the time is in “{{stage_name}}”: typically {{stage}}, from {{prs}}.",
      no_prod: "{{merged}} merged. None could be traced to {{prod}}.",
      empty: "No section has data in the period.",
    },
    review: {
      default:
        "Once a PR is ready, its first approval typically takes {{review_time}}[[review_time]].",
      no_previous:
        "Once a PR is ready, its first approval typically takes {{review_time}}, from {{prs}}.",
      empty: "The time to approval is known for no PR in the period.",
    },
    open_prs: {
      default: "{{open}} open, {{long}} of them for {{long_days}} or longer.",
      none_long: "{{open}} open, 0 of them for {{long_days}} or longer.",
      not_reporting: "Bitbucket sends no data for the team.",
      empty: "No PR is open right now.",
    },
    build_duration: {
      default:
        "{{duration_name}}: typically {{duration}}, longest in {{slowest_name}} with {{slowest}}. Slower than in its own previous period: {{slower}} of {{compared}}.",
      no_previous:
        "{{duration_name}}: typically {{duration}}, longest in {{slowest_name}} with {{slowest}}.",
      no_slowest: "{{duration_name}}: typically {{duration}}, from {{runs}}.",
      no_duration:
        "{{runs_name}}: {{runs}}, 0 of them successful, so no typical duration.",
      not_reporting: "The CI sends no data for the team.",
      empty: "No builds in the period.",
    },
    build_agents: {
      default:
        "{{wait_name}}: typically {{wait}} waiting for a build agent ({{runs}}), typical duration {{duration}}.",
      long_wait:
        "{{wait_name}}: typically {{wait}} waiting for a build agent ({{runs}}), a large part of the typical duration of {{duration}}.",
      not_reporting: "The CI sends no data for the team.",
      empty: "No build reports when it got a build agent.",
    },
    build_hotspots: {
      default:
        "{{hotspots_name}}: {{hotspots}} slower or failing more often, share of the CI time in failed builds {{failed_time}}.",
      no_failed_time:
        "{{hotspots_name}}: {{hotspots}} slower or failing more often.",
      none: "{{compared_name}}: {{compared}} compared with the previous period, 0 of them marked as a hotspot.",
      not_compared:
        "{{runs_name}}: {{runs}}, no repo comparable with the previous period.",
      not_reporting: "The CI sends no data for the team.",
      empty: "No builds in the period.",
    },
    deploys: {
      default:
        "{{deploys}} on {{deploys_name}}, {{releases}} of them with a new version.",
      maybe_unattributed:
        "No deploy on {{unattributed_name}} is assigned to this project. Without a known project: {{unattributed}}.",
      not_reporting: "Argo CD sends no data for the team.",
      none_succeeded: "No deploy on {{prod}} succeeded in the period.",
      empty: "No deploy on {{prod}} in the period.",
    },
    mix: {
      default: "Of the merged PRs: {{share_list}}.",
      not_reporting: "Bitbucket sends no data for the team.",
      empty: "No PR was merged in the period.",
    },
    costs: {
      default:
        "{{total}} spent in the period. A merged PR cost {{per_pr}} on average, promotions not counted.",
      no_merged: "{{total}} spent in the period, no merged PR with a review.",
      empty: "No noergler reviews in the period.",
    },
    facts: {
      default:
        "Every number down to its row: {{prs}}, {{runs}} and {{deploys}}, the running week and open PRs included.",
      empty: "No entries in the period.",
    },
  },
  why: {
    means: "What does this mean?",
    watch: "Look closer when",
    def: "How it is counted",
    basis: "Data basis",
    filters: "Limited to",
    coverage: "Completeness",
  },
  frameworksLabel: "Classification",
  chart: {
    noData: "no reliable data",
  },
  overview: {
    title: "Assessment",
    intro: "What the last {{weeks}} whole weeks show, and where most moves.",
    assess: {
      ask: "↻ Assess again",
      askFirst: "Assess now",
      running: "running …",
      cooldown: "Can be asked again from {{time}}",
      madeAt: "Assessment of {{date}}",
      trigger: {
        scheduled: "scheduled",
        manual: "on request",
      },
      next: "Next: {{date}}",
      older_one:
        "This assessment is of {{date}}. {{count, num}} week has been added since.",
      older_other:
        "This assessment is of {{date}}. {{count, num}} weeks have been added since.",
      nextStep: "Next step",
      derivation: "Derivation",
      restHead: "Repos without a finding or a verdict",
      runningNote:
        "The assessment of {{weeks}} is running, usually under a minute.",
      failed: "The last assessment failed: {{detail}}",
      askFailed: "Could not start the assessment: {{detail}}",
      outdated:
        "The latest assessment rests on older rules and is no longer shown. Below is what the current rules see.",
      outdatedAsk: " “Assess again” writes it anew.",
      limitsLabel: "What limits this assessment",
      limit: {
        starts: "{{source}} has only sent data since {{date}}.",
        // After page.lost or page.lostOngoing.
        silence: " So the PR numbers stay without a verdict.",
        silenceProduct:
          " So the PR numbers stay without a verdict, and deploys and builds too: they find their project only through Bitbucket.",
        silent_end:
          "{{source}} has sent no data since {{from}}, up to the end of the period. The assessment says nothing about these numbers.",
      },
      reason: {
        no_baseline:
          "No full comparison with the previous period yet: not every number has a value there to compare with.",
        no_baseline_none:
          "No comparison possible yet: there is no comparable data for the previous period.",
        notMeasurable: {
          bitbucket: "Not measurable: Bitbucket sends no data for the team.",
          argocd: "Not measurable: Argo CD sends no data for the team.",
          no_merged:
            "Not measurable: no PR merged in these weeks counts as work.",
          no_release: "Nothing went to {{prod}} in these weeks.",
          to_prod_one:
            "Not measurable: {{count, num}} PR was merged in these weeks and could not be traced to {{prod}}.",
          to_prod_other:
            "Not measurable: {{count, num}} PRs were merged in these weeks, none could be traced to {{prod}}.",
          to_prod_rolled_one:
            "Not measurable: {{count, num}} PR of a repo that is rolled out was merged in these weeks and could not be traced to {{prod}}.",
          to_prod_rolled_other:
            "Not measurable: of {{count, num}} merged PRs of repos that are rolled out, none could be traced to {{prod}}.",
        },
      },
      librariesOnly:
        "This project holds only libraries; they are not rolled out.",
      librariesOnlyTeam:
        "Every merged PR is in a library; libraries are not rolled out.",
      quiet: "Nothing stands out in these weeks.",
      source: {
        bitbucket: "Bitbucket",
        pipeline: "CI",
        argocd: "Argo CD",
        noergler: "noergler",
      },
      focus: "In focus",
      focusBy: "by weight of the findings",
      scopeAll: "Team {{team}}, all projects",
      scopeProduct: "Team {{team}}, project {{product}}",
      col: {
        good: "Running well",
        bad: "Stuck",
        done: "Resolved",
        hint: "Hints",
        limit: "Cannot be judged",
      },
      colSub: {
        hint: "no finding, for your information",
        limit: "the data says nothing about it",
      },
      state: {
        // A state's words hold the unit's number as a span (days, wdDat, …)
        // or with its own noun: valueN is value_one / value_other by the
        // value, ofN its base, minN the second threshold, singular for one.
        // {{n}} is the backend's value.
        span: {
          minutes_one: "{{n}} minute",
          minutes_other: "{{n}} minutes",
          wd_one: "{{n}} working day",
          wd_other: "{{n}} working days",
          wdDat_one: "{{n}} working day",
          wdDat_other: "{{n}} working days",
          days_one: "{{n}} day",
          days_other: "{{n}} days",
          daysDat_one: "{{n}} day",
          daysDat_other: "{{n}} days",
        },
        unitWord: {
          project_one: "project",
          project_other: "projects",
          repo_one: "repo",
          repo_other: "repos",
          app_one: "App",
          app_other: "Apps",
          branch_one: "branch",
          branch_other: "branches",
          botBranch_one: "bot branch",
          botBranch_other: "bot branches",
        },
        of: {
          project_one: "{{k}} of {{n}} project",
          project_other: "{{k}} of {{n}} projects",
          repo_one: "{{k}} of {{n}} repo",
          repo_other: "{{k}} of {{n}} repos",
          app_one: "{{k}} of {{n}} App",
          app_other: "{{k}} of {{n}} Apps",
          branch_one: "{{k}} of {{n}} branch",
          branch_other: "{{k}} of {{n}} branches",
          botBranch_one: "{{k}} of {{n}} bot branch",
          botBranch_other: "{{k}} of {{n}} bot branches",
        },
        more: "show {{count, num}} more",
        less: "show fewer",
        since: "since {{date}}",
        sinceAtLeast: "since {{date}} at the latest",
        asOf: "as of {{date}}",
        unjudged: "{{n}} {{unit}} with too little data",
        held: "(just under the limit, so still named)",
        twoSprints: "(for two sprints or longer)",
        folded:
          "{{label}}: {{value}}, notably worse than in the previous period",
        unitFacts: "See {{name}} in today's data",
        facts: "See today's “{{term}}” in the data →",
        no_release: {
          title: "No release to {{prod}} for long",
          unit_one:
            "last release {{daysDat}} ago ({{names}}), {{count, num}} PR merged since",
          unit_other:
            "last release {{daysDat}} ago ({{names}}), {{count, num}} PRs merged since",
          threshold_one:
            "Agreement: at least one release to {{prod}} per sprint. Reported when no release came for more than {{n}} day.",
          threshold_other:
            "Agreement: at least one release to {{prod}} per sprint. Reported when no release came for more than {{n}} days.",
          rule: "Counted are projects that are rolled out and worked on. An App's first known deploy counts as a release.",
        },
        release_due: {
          title: "Release to {{prod}} due soon",
          unit: "last release {{daysDat}} ago ({{names}})",
          threshold_one:
            "Agreement: at least one release to {{prod}} per sprint. A hint when no release came for more than {{n}} day.",
          threshold_other:
            "Agreement: at least one release to {{prod}} per sprint. A hint when no release came for more than {{n}} days.",
          rule: "Still within the agreement: a hint before it is broken.",
        },
        not_on_prod: {
          title: "Merged PRs not on {{prod}} for long",
          unit_one:
            "{{count, num}} merged PR not on {{prod}} yet, for {{daysDat}}",
          unit_other:
            "{{count, num}} merged PRs not on {{prod}} yet, the oldest for {{daysDat}}",
          threshold_one: "Agreement: at most {{n}} day from merge to {{prod}}.",
          threshold_other:
            "Agreement: at most {{n}} days from merge to {{prod}}.",
          rule: "Counted are PRs of repos that are rolled out, from their arrival on the default branch; libraries are not.",
        },
        slow_to_prod: {
          title: "Long wait from merge to {{prod}}",
          unit_one:
            "typically {{days}} from merge to {{prod}}, from {{count, num}} PR",
          unit_other:
            "typically {{days}} from merge to {{prod}}, from {{count, num}} PRs",
          threshold_one:
            "Agreement: at most {{n}} day from merge to {{prod}}. Judged from {{minN}}.",
          threshold_other:
            "Agreement: at most {{n}} days from merge to {{prod}}. Judged from {{minN}}.",
          min_one: "{{n}} PR",
          min_other: "{{n}} PRs",
          rule: "The typical value over the PRs merged in the period that reached {{prod}} by its end.",
        },
        merge_pause: {
          title: "Hardly merged while approved PRs waited",
          unit_one:
            "week {{week}}: {{count, num}} PR merged instead of typically {{typical}}, while {{valueN}} at the week's end ({{names}})",
          unit_other:
            "week {{week}}: {{count, num}} PRs merged instead of typically {{typical}}, while {{valueN}} at the week's end ({{names}})",
          unitLost_one:
            "week {{week}}: {{count, num}} PR merged instead of typically {{typical}} (leaving out the days Bitbucket sent no data), while {{valueN}} at the week's end ({{names}})",
          unitLost_other:
            "week {{week}}: {{count, num}} PRs merged instead of typically {{typical}} (leaving out the days Bitbucket sent no data), while {{valueN}} at the week's end ({{names}})",
          value_one: "{{n}} approved PR was open",
          value_other: "{{n}} approved PRs were open",
          threshold:
            "Reported when a week has at most {{n}} of the typical merges while {{minN}} or more were open at the week's end.",
          min_one: "{{n}} approved PR",
          min_other: "{{n}} approved PRs",
          rule: "Against the project's typical week. Approved means a person other than the author approved it, the approval still stands at the week's end, and nobody asks for changes. Why nothing was merged the data does not show.",
        },
        approved_waiting: {
          title: "Approved, but not merged",
          unit_one:
            "{{count, num}} approved PR waits for its merge, for {{wdDat}}",
          unit_other:
            "{{count, num}} approved PRs wait for their merge, the oldest for {{wdDat}}",
          threshold_one:
            "Reported from {{minN}} per repo waiting longer than {{n}} working day.",
          threshold_other:
            "Reported from {{minN}} per repo waiting longer than {{n}} working days.",
          min_one: "{{n}} PR",
          min_other: "{{n}} PRs",
          rule: "Approved means a person other than the author approved the PR, and the approval still stands. A PR someone asks changes for does not wait for its merge.",
        },
        bot_loop: {
          title: "Bot branch burning CI time on failed builds",
          unit: "{{valueN}} in a row, {{ci}} of CI time",
          value_one: "{{n}} failed build",
          value_other: "{{n}} failed builds",
          threshold_one: "Reported from {{n}} failed build in a row.",
          threshold_other: "Reported from {{n}} failed builds in a row.",
          rule: "CI time used up, no finding about the team's code.",
        },
        untraced: {
          title: "Not measurable whether merged PRs are on {{prod}}",
          unit_one: "{{n}} of {{ofN}} not placeable: {{reason}}",
          unit_other: "{{n}} of {{ofN}} not placeable, mostly: {{reason}}",
          of_one: "{{n}} merged PR",
          of_other: "{{n}} merged PRs",
          rule: "For these PRs riptide cannot tell whether and when they reached {{prod}}. The agreement on the time to {{prod}} is not measurable there.",
        },
        unattributed: {
          title: "Releases to {{prod}} without a project",
          unit_one: "{{n}} release to {{prod}} belongs to no project",
          unit_other: "{{n}} releases to {{prod}} belong to no project",
          rule: "Their change in the GitOps repo is unknown to Bitbucket. So for their projects the agreement of one release per sprint is not measurable.",
        },
        no_prod_stage: {
          title: "Argo CD sends no data for the stage {{prod}}",
          unit: "Argo CD reports deploys to {{names}}, none to {{prod}}",
          rule: "The stage configuration in riptide or Argo CD's notification is off.",
        },
        deploy_failing: {
          title: "Last deploy to {{prod}} failed",
          unit_one:
            "no successful deploy for {{wdDat}}, {{count, num}} attempt",
          unit_other:
            "no successful deploy for {{wdDat}}, {{count, num}} attempts",
          threshold_one:
            "Reported from {{n}} working day without a successful deploy.",
          threshold_other:
            "Reported from {{n}} working days without a successful deploy.",
          rule: "The App's last deploy to {{prod}} failed, and none succeeded since.",
        },
        deploy_failures: {
          title: "Deploys to {{prod}} fail again and again",
          unit_one:
            "{{valueN}} deploys failed in a row, each time until one succeeded again; {{count, num}} deploy in the period",
          unit_other:
            "{{valueN}} deploys failed in a row, each time until one succeeded again; {{count, num}} deploys in the period",
          value_one: "{{n}} time",
          value_other: "{{n}} times",
          threshold_one: "Reported from {{n}} time in the period.",
          threshold_other: "Reported from {{n}} times in the period.",
          rule: "Several failed tries in a row count once.",
        },
        first_review_wait: {
          title: "PRs wait for a first review",
          unitOldest_one:
            "{{count, num}} PR waits for a first review, for {{wdDat}}",
          unitOldest_other:
            "{{count, num}} PRs wait for a first review, the oldest for {{wdDat}}",
          unitTypical_one:
            "first review typically after {{wdDat}}, from {{count, num}} PR",
          unitTypical_other:
            "first review typically after {{wdDat}}, from {{count, num}} PRs",
          threshold_one:
            "Reported from {{minN}} waiting longer than {{n}} working day, or when the first review typically takes that long.",
          threshold_other:
            "Reported from {{minN}} waiting longer than {{n}} working days, or when the first review typically takes that long.",
          min_one: "{{n}} PR",
          min_other: "{{n}} PRs",
          rule: "PRs that are no drafts any more and have no reaction from a person yet. Bots' PRs not counted.",
        },
        trunk_failing: {
          title: "Builds on the default branch failing for long",
          unit_one: "failed for {{wd}}, {{count, num}} failed build",
          unit_other: "failed for {{wd}}, {{count, num}} failed builds",
          threshold_one:
            "Reported from {{minN}} over more than {{n}} working day.",
          threshold_other:
            "Reported from {{minN}} over more than {{n}} working days.",
          min_one: "{{n}} failed build",
          min_other: "{{n}} failed builds",
          rule: "From the first failed build to the next successful one, per default branch. Release builds not counted.",
        },
        branch_failing: {
          title: "A branch's builds fail again and again",
          unit: "{{valueN}} in a row",
          value_one: "{{n}} failed build",
          value_other: "{{n}} failed builds",
          threshold_one:
            "Reported from {{n}} failed build in a row over at least {{within}}.",
          threshold_other:
            "Reported from {{n}} failed builds in a row over at least {{within}}.",
          rule: "A person's feature or bugfix branch. Bots' branches not counted.",
        },
        flaky_builds: {
          title: "Flaky builds",
          unit: "{{kind}}: {{n}} of {{ofN}} {{valueN}} on the next try without a change",
          value_one: "passed",
          value_other: "passed",
          of_one: "{{n}} failed build",
          of_other: "{{n}} failed builds",
          threshold:
            "Reported from {{minN}} when such make up at least {{n}} of all failed builds.",
          min_one: "{{n}} such build",
          min_other: "{{n}} such builds",
          rule: "Failed, then successful on the same commit. A lower bound: retries inside a build riptide does not see.",
        },
        long_builds: {
          title: "Builds take long",
          unit_one:
            "{{kind}}: typically {{minutes}}, from {{count, num}} successful build",
          unit_other:
            "{{kind}}: typically {{minutes}}, from {{count, num}} successful builds",
          threshold_one:
            "Reported when a successful build typically takes longer than {{n}} minute, from at least {{minN}}.",
          threshold_other:
            "Reported when a successful build typically takes longer than {{n}} minutes, from at least {{minN}}.",
          min_one: "{{n}} build",
          min_other: "{{n}} builds",
          rule: "The typical duration of successful builds, per repo and build kind.",
        },
        release_failing: {
          title: "Release builds fail",
          unit: "{{count, num}} of {{ofN}} failed ({{n}})",
          of_one: "{{n}} release build",
          of_other: "{{n}} release builds",
          threshold:
            "Reported from {{minN}} when failed ones make up at least {{n}} of all release builds.",
          min_one: "{{n}} failed release build",
          min_other: "{{n}} failed release builds",
          rule: "Failed release builds, per repo.",
        },
        builds_silent: {
          title: "CI reports no builds for a repo any more",
          unit_one:
            "{{valueN}} merged, no build reported; in the {{withinDat}} before, {{count, num}} build",
          unit_other:
            "{{valueN}} merged, no build reported; in the {{withinDat}} before, {{count, num}} builds",
          value_one: "{{n}} PR",
          value_other: "{{n}} PRs",
          threshold_one:
            "Reported from {{minN}} in the last {{n}} working day without a reported build.",
          threshold_other:
            "Reported from {{minN}} in the last {{n}} working days without a reported build.",
          min_one: "{{n}} merged PR",
          min_other: "{{n}} merged PRs",
          rule: "Whether it builds the data does not show: maybe the CI only stopped reporting.",
        },
        big_prs: {
          title: "Many big PRs",
          unit_one:
            "{{count, num}} of {{ofN}} changes more than {{minN}} ({{n}})",
          unit_other:
            "{{count, num}} of {{ofN}} change more than {{minN}} ({{n}})",
          of_one: "{{n}} PR",
          of_other: "{{n}} PRs",
          threshold:
            "Reported when at least {{n}} of the PRs change more than {{minN}}.",
          min_one: "{{n}} line",
          min_other: "{{n}} lines",
          rule: "Share of the merged PRs with a known size.",
        },
        fast_approval: {
          title: "Big PRs approved fast",
          unit_one:
            "{{n}} big PR approved within {{within}}, without a comment before",
          unit_other:
            "{{n}} big PRs approved within {{within}}, without a comment before",
          threshold_one:
            "Reported from {{n}} PR over {{minN}} approved within {{within}}.",
          threshold_other:
            "Reported from {{n}} PRs over {{minN}} approved within {{within}}.",
          min_one: "{{n}} line",
          min_other: "{{n}} lines",
          rule: "Without a person's comment before. The data shows the time, not how they were reviewed.",
        },
        unapproved: {
          title: "Merged without approval",
          unit: "{{count, num}} of {{ofN}} without a person's approval ({{n}})",
          of_one: "{{n}} merged PR",
          of_other: "{{n}} merged PRs",
          threshold:
            "Reported from {{minN}} per repo when at least {{n}} lack an approval.",
          min_one: "{{n}} merged PR",
          min_other: "{{n}} merged PRs",
          rule: "Housekeeping PRs and bots' PRs not counted.",
        },
        late_decline: {
          title: "PRs declined after long work",
          unit_one:
            "{{n}} PR declined after more than {{withinDat}} ({{names}})",
          unit_other:
            "{{n}} PRs declined after more than {{withinDat}} ({{names}})",
          threshold_one: "Reported from {{n}} such PR in the team.",
          threshold_other: "Reported from {{n}} such PRs in the team.",
          rule: "Work that did not land. Not counted when a later PR from the same branch carries it on.",
        },
        branch_life: {
          title: "Branches live long before the PR is ready",
          unit_one:
            "typically {{wd}} from the first commit until the PR is ready, from {{count, num}} PR",
          unit_other:
            "typically {{wd}} from the first commit until the PR is ready, from {{count, num}} PRs",
          threshold_one:
            "Reported from typically more than {{n}} working day, from at least {{minN}}.",
          threshold_other:
            "Reported from typically more than {{n}} working days, from at least {{minN}}.",
          min_one: "{{n}} PR",
          min_other: "{{n}} PRs",
          rule: "A lower bound: a rebase resets the first commit.",
        },
        branch_open: {
          title: "Branches without a PR, worked on for long",
          unit_one:
            "{{count, num}} branch without a PR worked on, for {{daysDat}} ({{names}})",
          unit_other:
            "{{count, num}} branches without a PR worked on, the oldest for {{daysDat}} ({{names}})",
          threshold_one:
            "Reported from one branch without a PR worked on for more than {{n}} day, last pushed at most {{withinDat}} ago.",
          threshold_other:
            "Reported from one branch without a PR worked on for more than {{n}} days, last pushed at most {{withinDat}} ago.",
          rule: "Branches that PRs target and bots' branches not counted. A branch silent as long as “Branches without a PR, silent for long” reports counts its work anew from the next push.",
        },
        branch_silent: {
          title: "Branches without a PR, silent for long",
          unit_one:
            "{{count, num}} branch without a PR not pushed any more ({{names}})",
          unit_other:
            "{{count, num}} branches without a PR not pushed any more ({{names}})",
          threshold_one:
            "Reported from {{minN}} per repo, not pushed for more than {{n}} day.",
          threshold_other:
            "Reported from {{minN}} per repo, not pushed for more than {{n}} days.",
          min_one: "{{n}} branch without a PR",
          min_other: "{{n}} branches without a PR",
          rule: "Whether they still exist Bitbucket does not report.",
        },
        unmeasurable: {
          title: "{{was}}: no longer measurable",
          unit: "",
          rule: "A week ago this still held here; now the data does not suffice to judge it. That does not mean it is solved.",
        },
      },
      tallyLabel: "Tally",
      sparkAria: "Per week, previous period: {{prev}}; now: {{cur}}",
      tally: {
        good: "running well",
        done: "resolved",
        bad: "stuck",
        hint: "hints",
        limit: "cannot be judged",
        talk: "to talk about",
        ofRepos: "of {{repos}}",
        calm_one: "active repo without a finding",
        calm_other: "active repos without a finding",
        unjudged_one: "repo with too little data",
        unjudged_other: "repos with too little data",
      },
      calmLine_one: "Of {{count, num}} active repo: {{parts}}.",
      calmLine_other: "Of {{count, num}} active repos: {{parts}}.",
      calmPart: "{{count, num}} without a finding",
      unjudgedPart: "{{count, num}} with too little data for a verdict",
      idleLine_one: "{{n}} repo idle that was active in the previous period.",
      idleLine_other:
        "{{n}} repos idle that were active in the previous period.",
      noGain: "No gain that counts as evidence.",
      stuckBelow: "No card of its own: the findings are further down.",
      waitingAll_one: "{{count, num}} waits for {{what}}",
      waitingAll_other: "all {{count, num}} wait for {{what}}",
      waitingOn: "waits for {{what}}: {{count, num}}",
      allDraft_one: "{{count, num}} is a draft",
      allDraft_other: "all {{count, num}} are drafts",
      seen_one: "seen {{count, num}} time before",
      seen_other: "seen {{count, num}} times before",
      kind: {
        pr_jam: "PR jam",
        slower_build: "got slower",
        failing_more: "fails more often",
        change: "notable change",
      },
      title: {
        data_gap: "{{source}} sends no data",
        pr_jam: "{{repo}}: PRs pile up",
        slower_build: "{{repo}}: {{kind}} slower than in the previous period",
        failing_more: "{{repo}}: {{kind}} fail more often",
        changeGood: "{{label}}: notably better",
        changeBad: "{{label}}: notably worse",
        agent_wait: "{{kind}} wait for build agents",
        resolved: "{{what}}: resolved",
      },
      rule: {
        data_gap:
          "The source stopped sending data before the end of the period. So its numbers say nothing about the team's work.",
        pr_jam:
          "{{min}} or more PRs open {{days}} days or longer, drafts not counted. Why they wait the data does not show: a merge stop, a dependency, holidays or nobody feeling responsible.",
        slower_build:
          "The typical successful build takes at least {{factor}} times as long as in the previous period. The repo is compared with itself, not with others. What inside the build got slower the data does not show.",
        failing_more:
          "Builds fail far more often than in the previous period. Whether tests, infrastructure or real breakage, the data does not show.",
        changeGood:
          "Notably better than in the previous period: past the threshold for a notable change.",
        changeBad:
          "Notably worse than in the previous period: past the threshold for a notable change. Why, the data does not show.",
        agent_wait:
          "For {{share}} of the typical build time or more, and at least {{minutes}} minutes, the build waits for a free build agent. That is the platform's capacity, not the build.",
        resolved:
          "The latest assessment raised it; now the value is back where it was before, or better.",
        resolvedState:
          "A week ago this still held here, now no more: the value is clearly below the limit again, or the merge pause or the run of failed builds is over. The card shows it with its date.",
      },
      factsOf: "View the facts of {{repo}} →",
      driver: "Mostly {{repo}}: {{share}} of the rise",
      retro: "Retro",
      retroBox: "For the next retro",
      copy: "Copy as Markdown",
      copied: "copied",
      questionFixed: {
        feature_share: "Is the share of feature work where we want it?",
        untracked: "PRs without a Jira key: on purpose or forgotten?",
        wasted_share: "Why do we review PRs we then drop?",
        cost_per_kloc: "Is the review spend worth what it finds?",
        open_prs: "More work under way, or more left lying?",
        first_touch: "Does that fit how we review?",
      },
      also: "Also spotted:",
      weeksUnit: "{{n}} weeks",
      lever: {
        walk_prs:
          "walk through the PRs one by one: review, merge, close or park them on purpose",
        ask_why_waiting:
          "find out what they wait on: a merge stop, a dependency, or nobody feeling responsible",
        inspect_build_log:
          "look in the build log of the slowest builds which step takes the time",
        inspect_failures:
          "look at the failed builds: the same failure each time, or a different one?",
        platform_agents: "talk with the platform team about more build agents",
        find_what_changed:
          "first find out what changed, then agree on something",
        name_what_helped: "name what helped, so it stays",
        check_source: "check how the source is connected to riptide",
        plan_release:
          "plan the next release to {{prod}}, or name what holds it",
        inspect_deploys:
          "look at the failed deploys in Argo CD: the same error each time, or a different one?",
        stop_bot_loop:
          "look at the bot branch: fix what its builds trip over, or close it",
        walk_branches:
          "go through the branches: delete the finished ones, open a PR or park the rest on purpose",
      },
      label: {
        silent_days: "days without data",
        open_long: "long-open PRs",
        failure_rate: "builds failed",
        build_p50: "typical successful build",
        build_wait_p50: "waiting for a build agent",
        deploy_per_week: "releases to {{prod}} per week",
        deploy_success: "successful deploys",
        lead_time_p50: "time from first commit to {{prod}}",
        review_p50: "ready to first approval",
        within_day: "merged within a day",
        jammed_repos: "jammed repos",
        build_success: "successful builds",
        merged_per_week: "merged PRs per week",
        batch_size: "changed lines per PR",
        wip_weeks: "of work standing open",
        feature_share: "feature PRs",
        untracked: "PRs without a Jira key",
        wasted_share: "review spend on dropped PRs",
        cost_per_kloc: "review spend per 1000 lines",
        open_prs: "open PRs",
        first_touch: "approvals without a comment before",
      },
      waiting: {
        draft: "draft",
        first_review: "first review",
        review: "review",
        changes: "changes",
        merge: "merge",
      },
    },
    sinceNote:
      "Argo CD only sends data since {{date}}: the weeks before are empty, the value per week applies from then on.",
    sinceLow: " Less than a week of data: not very reliable.",
    throughput:
      "How often, how fast and how reliably does code reach {{prod}}?",
    throughputText: "Typical means: half of the cases lie above, half below.",
    freq: {
      label: "Releases to {{prod}}",
      dora: "DORA · Deployment frequency",
      question: "How often does new code reach {{prod}}?",
      unit: "per week, on average",
      note_one: "{{count, num}} release in the period",
      note_other: "{{count, num}} releases in the period",
      noDeploys: "no deploys in the period",
      noneSucceeded: "no successful deploy in the period",
      notReporting: "Argo CD sends no data for the team yet",
      direction: "more often is better",
      directionWhy: "smaller releases, less risk per release",
      firstSeen_one:
        "{{count, num}} first deploy in the first {{days}} days of Argo CD data not counted: whether it brought a new version is unknown",
      firstSeen_other:
        "{{count, num}} first deploys in the first {{days}} days of Argo CD data not counted: whether they brought a new version is unknown",
      unattributed_one: "{{count, num}} deploy not attributable to a project",
      unattributed_other:
        "{{count, num}} deploys not attributable to a project",
      infra_one: "{{count, num}} deploy of infrastructure apps not counted",
      infra_other: "{{count, num}} deploys of infrastructure apps not counted",
      means:
        "How often new code reaches the users. Frequent small releases carry little risk per release and bring feedback early.",
      watch:
        "the weeks swing widely or releases stop: then changes pile up into big releases.",
      lever: "smaller changes, automated deploys, no fixed release date.",
      def: "Successful deploys to {{prod}} with a new version: the version differs from the previous deploy of the same app, or it is the first deploy of an app going live. A change in the GitOps repo that updates several apps counts once. Divided by the weeks in the period in which Argo CD sent data. Deploys of infrastructure apps do not count: they belong to no project of the team.",
      basis: "{{releases}}, {{resyncs}} and {{firstSeen}}, from {{syncs}}.",
      basisFirst_one:
        " Of them, {{count, num}} release as an app's first deploy.",
      basisFirst_other:
        " Of them, {{count, num}} releases as an app's first deploy.",
      filterSucceeded: "successful deploys only",
      filterStage: "{{prod}} only",
      filterImages: "with a new version only",
      filterRevision: "once per change in the GitOps repo",
      coverageFirst:
        "In the first {{days}} days of Argo CD data an app's first deploy has no predecessor: whether it brought a new version is unknown, so it does not count as a release. After that an app's first deploy counts as a release: the app goes live.",
      coverageAll:
        "Every deploy is comparable: an app's first deploy after the first {{days}} days of Argo CD data counts as a release.",
      coverageInfra_one:
        " Not counted: {{count, num}} deploy of infrastructure apps that belong to no project of the team ({{apps}}).",
      coverageInfra_other:
        " Not counted: {{count, num}} deploys of infrastructure apps that belong to no project of the team ({{apps}}).",
      coverageUnattributed_one:
        " {{count, num}} deploy belongs to no project: neither its change in the GitOps repo nor another deploy of its app names one. It counts in the whole team's view, in no project view.",
      coverageUnattributed_other:
        " {{count, num}} deploys belong to no project: neither their change in the GitOps repo nor another deploy of their app names one. They count in the whole team's view, in no project view.",
    },
    lead: {
      label: "Time from first commit to {{prod}}",
      dora: "DORA · Change lead time",
      question: "How long until a PR's work reaches the users?",
      noHuman: "no merged PR traced to {{prod}}",
      slowest_one: "the slowest 10 %: over {{p90}} · from {{count, num}} PR",
      slowest_other: "the slowest 10 %: over {{p90}} · from {{count, num}} PRs",
      directionWhy: "faster feedback from real users",
      lowSample: "Fewer than {{n}} PRs: not very reliable",
      means:
        "The time in which a finished change helps no user yet. Long means: feedback comes late, failures are hard to pin to a change, releases grow big.",
      watch:
        "the slowest 10 % sit far above the typical value: then single changes get stuck, often until a release date.",
      lever:
        "the sections where most of the time goes. Which ones they are, “Where does a change wait?” shows further down.",
      def: "Per PR, from its first commit to the first deploy to {{prod}} that contains it. Counted are the PRs merged in the period that were on {{prod}} by its end. Bots' PRs and libraries' PRs do not count.",
      basis_one:
        "From {{count, num}} PR, merged in the period and on {{prod}} by its end.",
      basis_other:
        "From {{count, num}} PRs, merged in the period and on {{prod}} by its end.",
      filterBots: "no bots",
      coverage_one:
        "{{traced, num}} of {{count, num}} merged PR traced to {{prod}}: found by the compare link in the release commit or by the version a build built. A release with neither is missing here.",
      coverage_other:
        "{{traced, num}} of {{count, num}} merged PRs traced to {{prod}}: found by the compare link in the release commit or by the version a build built. A release with neither is missing here.",
      traced_one:
        "{{traced, num}} of {{count, num}} merged PR traced to {{prod}}",
      traced_other:
        "{{traced, num}} of {{count, num}} merged PRs traced to {{prod}}",
      notYet: "{{count, num}} not on {{prod}} yet",
      unmeasured:
        "{{count, num}} of them with no known first commit, not counted in the time",
    },
    dsucc: {
      label: "Successful deploys",
      dora: "not a DORA metric",
      question: "Does the rollout itself work?",
      unit: "of deploys",
      note_one: "{{failed, num}} of {{count, num}} deploy failed",
      note_other: "{{failed, num}} of {{count, num}} deploys failed",
      direction: "higher is better",
      means:
        "Whether the rollout itself works: an aborted or failed deploy means someone has to step in.",
      watch:
        "the value drops: then deploys fail on configuration, resources or dependencies.",
      lever:
        "the apps' configuration, resources and dependencies; the failed deploys are under “Data” below, mostly the same app or the same cause.",
      def: "Share of deploys to {{prod}} Argo CD reports as successful among all finished deploys. Failed ones and ones aborted with an error count as failed. Not a DORA metric: the change fail rate counts deploys after which someone has to step in, even when the deploy itself succeeded.",
      basis_one:
        "{{count, num}} finished deploy, {{failed, num}} of them failed.",
      basis_other:
        "{{count, num}} finished deploys, {{failed, num}} of them failed.",
      filterFinished: "finished deploys only",
      coverage:
        "Only deploys Argo CD reported; deploys of infrastructure apps do not count.",
    },
    instability:
      "Trouble after a rollout is not measured (DORA: Change fail rate, Deployment rework rate, Failed deployment recovery time): a source that says which release caused an incident is missing.",
  },
  flow: {
    stage: {
      coding: "Coding",
      codingDesc: "first commit → PR ready",
      review: "Review",
      reviewDesc: "PR ready → first approval",
      merge: "Merge",
      mergeDesc: "approval → merged",
      toPre: "To {{pre}}",
      toPreDesc: "merged → on {{pre}}",
      toProdPre: "From {{pre}} to {{prod}}",
      toProd: "From merge to {{prod}}",
      toProdDescPre: "on {{pre}}, else from merge → on {{prod}}",
      toProdDesc: "merged → on {{prod}}",
    },
    bucket: {
      days: "1–3 days",
      overDays: "> 3 days",
      upTo: "up to {{d}}",
      from: "from {{d}}",
    },
    chainTitle: "Share of each section in the time to {{prod}}",
    chainSub:
      "The typical duration of each section, for the merged PRs of the repos that are rolled out. They are the same PRs as in the time from first commit to {{prod}} above.",
    leadTo: "From first commit to {{env}}:",
    typicalSlowest: "typical · the slowest 10 %: over {{p90}}",
    shareAria: "Share of the time to {{prod}}: {{parts}}",
    ofTime: "· {{share}} of the time",
    hot: "Most of the time is in “{{name}}”",
    hotRest: ": {{share}} of the time to {{prod}}.",
    noProd:
      "No PR could be traced to {{prod}} in this period. So there are no shares of the time to {{prod}}.",
    chainNote_one:
      "The last two sections count only PRs that can be tied to a deploy: {{traced, num}} of {{count, num}} merged PR traced to {{prod}}.",
    chainNote_other:
      "The last two sections count only PRs that can be tied to a deploy: {{traced, num}} of {{count, num}} merged PRs traced to {{prod}}.",
    notYet_one:
      "{{count, num}} merged PR not on {{prod}} yet, merged on {{date}}.",
    notYet_other:
      "{{count, num}} merged PRs not on {{prod}} yet, the oldest merged on {{date}}.",
    notPlaceable_one: "{{count, num}} merged PR not placeable: {{reasons}}.",
    notPlaceable_other: "{{count, num}} merged PRs not placeable: {{reasons}}.",
    reasonPart: "{{reason}} ({{count, num}})",
    lowerBound_one:
      "{{count, num}} traced PR may have reached {{prod}} with an earlier deploy that cannot be tied to a PR: its time to {{prod}} is an upper bound.",
    lowerBound_other:
      "{{count, num}} traced PRs may have reached {{prod}} with an earlier deploy that cannot be tied to a PR: their time to {{prod}} is an upper bound.",
    library_one:
      "{{count, num}} PR in libraries: they are never rolled out and do not count in the time to {{prod}}.",
    library_other:
      "{{count, num}} PRs in libraries: they are never rolled out and do not count in the time to {{prod}}.",
    perRepo_one: "Per repo ({{count, num}} repo)",
    perRepo_other: "Per repo ({{count, num}} repos)",
    colRepo: "Repo",
    colMerged: "Merged",
    colOnProd: "On {{prod}}",
    colNotYet: "Not on {{prod}} yet",
    colNotPlaceable: "Not placeable",
    colLibrary: "Library",
    oldestSince: "oldest merged on {{date}}",
    ridge: {
      title: "How the time spreads within each section",
      sub: "The same PRs as above, time on a log scale. Solid line: typical; dashed: from there the slowest 10 %.",
      caption: "Wait per section",
      colStage: "Section",
      few: "under {{min}} PRs: single PRs instead of a curve",
      none: "no PRs",
      tipN: "PRs",
      tipTypical: "typical",
      tipSlowest: "the slowest 10 %: over",
      tick: {
        min: "{{n}} min",
        h: "{{n}} h",
        d: "{{n}} d",
        w: "{{n}} wk",
      },
      note: "The far left also counts shorter waits, the far right longer ones.",
    },
    people: "People",
    title: "Where does a change wait?",
    lead: "The time to the user, split into sections.",
    fwLeadTime: "Change lead time, broken down",
    reviewTitle: "Review: fast, but how thorough?",
    review: {
      label: "Time to approval",
      question: "How long does a PR wait for its first approval?",
      note_one: "the slowest 10 %: over {{p90}} · {{count, num}} PR",
      note_other: "the slowest 10 %: over {{p90}} · {{count, num}} PRs",
      means:
        "How long a finished PR waits for its first approval. During that time the work stands still, and the author often starts on something new.",
      watch:
        "the slowest 10 % sit far above the typical value: single PRs are left lying, often big ones or ones without a clear reviewer.",
      lever:
        "Whether the team agreed on review times, how small the PRs are, and whether a reviewer is named right when a PR is opened.",
      def: "From the moment the PR is ready (opened; for a draft: marked ready) to the first approval by a reviewer who is a person.",
      basis_one: "{{count, num}} PR with an approval.",
      basis_other: "{{count, num}} PRs with an approval.",
      filterReviewer: "reviewer is not the author",
      coverage: "Complete, as far as Bitbucket sent data.",
    },
    touch: {
      label: "Approval without comment",
      question: "How often is the approval the reviewer's first reaction?",
      directionWhy: "a conversation starter",
      means:
        "How often the approval is the reviewer's first reaction. High means: review without visible discussion in Bitbucket.",
      watch:
        "the value rises together with very short review times: then changes may be waved through.",
      lever:
        "discussions outside Bitbucket, pairing, small PRs that need no comment.",
      def: "Share of approved PRs where the approval is the reviewer's first contact with the PR.",
      basis_one: "{{n, num}} of {{count, num}} approved PR.",
      basis_other: "{{n, num}} of {{count, num}} approved PRs.",
      filterComments: "without bots' comments",
      coverage: "riptide does not see spoken reviews and pairing.",
    },
    cycle: {
      label: "Merged within 24 h",
      question: "How many PRs are merged within 24 h of opening?",
      unit_one: "{{n, num}} of {{count, num}} PR",
      unit_other: "{{n, num}} of {{count, num}} PRs",
      direction: "more is better",
      directionWhy: "small PRs, fast review",
      means:
        "How many PRs are merged within 24 hours of opening. After that the author has mostly moved on; questions then cost double.",
      watch:
        "many PRs stay open for more than {{days}} days: mostly big PRs or ones waiting on someone.",
      lever: "smaller PRs, reviews asked for early.",
      def: "Per PR, the time from opening to merge. Typically it takes {{p50}}, the slowest 10 % over {{p90}}.",
      basis_one:
        "{{n, num}} of {{count, num}} PR by people, merged in the period.",
      basis_other:
        "{{n, num}} of {{count, num}} PRs by people, merged in the period.",
      filterMerged: "merged in the period",
      coverage:
        "PRs opened before the data began are missing: when they were opened is unknown. Seen opened: {{seen, num}} of {{total, num}} merged.",
    },
    histHead: "PRs by time from opening to merge",
    histLine: " · the line marks 24 h",
    histAria: "Time from opening to merge: {{parts}}",
  },
  throughput: {
    head: "How much work gets done, and in what portions?",
    scope:
      "People's PRs only: no bots, and no PRs that only lift a version to the next stage.",
    merged: {
      label: "Merged PRs per week",
      framework: "Flow Framework · Flow velocity",
      question: "How many PRs does the team finish with a merge per week?",
      unit: "per week, on average",
      note_one: "{{count, num}} PR merged in the period",
      note_other: "{{count, num}} PRs merged in the period",
      housekeeping_one: "{{count, num}} housekeeping PR not counted",
      housekeeping_other: "{{count, num}} housekeeping PRs not counted",
      housekeepingTitle:
        "The same title opened in {{repos}} or more repos within {{minutes}} minutes, without a person's approval and without a Jira key: upkeep across all repos with a tool, no work on the project.",
      umbrella_one: "{{count, num}} umbrella-branch merge not counted",
      umbrella_other: "{{count, num}} umbrella-branch merges not counted",
      umbrellaTitle:
        "The PR only carried other PRs' work to the default branch: they were merged into its branch or along with it. Those PRs count, it does not.",
      twice_one: "{{count, num}} PR counted twice, left out",
      twice_other: "{{count, num}} PRs counted twice, left out",
      twiceTitle:
        "The same branch already went into an umbrella branch with another PR and counts there. When the umbrella branch was merged, this PR was marked merged too: the same work, counted once.",
      since:
        "Bitbucket has only sent data since {{date}}: the weeks before are empty, the value per week applies from then on.",
      direction: "more is better",
    },
    batch: {
      label: "PR size",
      framework: "DORA capability · Working in small batches",
      question: "How large is a typical PR?",
      unit: "changed lines per PR, typical",
      note_one:
        "the largest 10 %: from {{p90}} · typically {{files}} · size known for {{n, num}} of {{count, num}} PR",
      note_other:
        "the largest 10 %: from {{p90}} · typically {{files}} · size known for {{n, num}} of {{count, num}} PRs",
      files_one: "{{count, num}} file",
      files_other: "{{count, num}} files",
      none: "No PR sizes in the period.",
      direction: "smaller is better",
    },
  },
  open: {
    title: "Open PRs: where do they pile up?",
    sub: "As of {{at}}, whenever opened. A PR open {{days}} days or more counts as long open; {{min}} long-open ones in the same repo are a jam; a draft never, it may wait. GitOps repos and bots left out.",
    jammed: {
      label: "Jammed repos",
      question:
        "In how many repos have {{min}} or more PRs been open {{days}} days or longer?",
      unit_one: "with {{count, num}} long-open PR",
      unit_other: "with {{count, num}} long-open PRs",
      note_one: "{{count, num}} PR long open in all",
      note_other: "{{count, num}} PRs long open in all",
      direction: "fewer is better",
      directionWhy:
        "several PRs left lying in the same repo are a jam; a single one is a single case",
    },
    all: {
      label: "Open PRs",
      question: "How many PRs are open right now?",
      unit: "typically {{p50}} old",
      note: "the oldest 10 %: over {{p90}}",
      directionWhy: "more open PRs can also mean more work under way",
    },
    longWaitOn: "The long-open ones wait on:",
    inactive_one:
      "{{count, num}} PR inactive: nothing in Bitbucket for {{days}} days, so in no number above. A merge Bitbucket did not report would look the same.",
    inactive_other:
      "{{count, num}} PRs inactive: nothing in Bitbucket for {{days}} days, so in no number above. A merge Bitbucket did not report would look the same.",
    unknown_one:
      "{{count, num}} PR in an unknown state: last seen before an outage in which Bitbucket sent no data; whether it was merged or closed since is unknown. In no number above.",
    unknown_other:
      "{{count, num}} PRs in an unknown state: last seen before an outage in which Bitbucket sent no data; whether they were merged or closed since is unknown. In no number above.",
    viewInactive: "View →",
    jam: "Jam",
    colRepo: "Repo",
    colOpen: "Open",
    colLong: "≥ {{days}} d",
    colMedian: "Age, typical",
    colWaiting: "Waiting on",
    colInactive: "Inactive",
    viewPRs: "View PRs →",
    none: "No PR is open right now.",
    mekko: {
      head: "Who waits on what: width = open PRs in the repo, height = share per wait, inactive ones left out.",
      aria: "Open PRs per repo, by what they wait on",
      of_one: "{{n}} of {{open}} open PR",
      of_other: "{{n}} of {{open}} open PRs",
      long: "{{long}} of them open ≥ {{days}} days",
      longMark: "open ≥ {{days}} days",
      draft: "not waiting on the team",
    },
    why: {
      means:
        "Every other PR number counts a PR only once it is merged. A PR open for weeks is missing there entirely; here it shows, per repo and with what it waits on.",
      watch:
        "several long-open PRs in the same repo wait for a first review: a reviewer is missing there, or the PRs are too big.",
      lever:
        "Whether a reviewer is named when a PR is opened, whether old PRs come up in the daily, and whether PRs nobody needs any more get closed.",
      def: "PRs open now, those opened this week included; compared with those open at the previous period's end. The age counts from its last turn to “ready for review”, else from its opening: time as a draft does not count, a draft has no age. Long open from {{days}} days, a jam from {{min}} long-open ones in the same repo. A draft is never long open and never forgotten: it waits on its author. Per repo the typical age, never the oldest one's: a single PR should not decide it.",
      basis_one: "{{count, num}} open PR, as of {{at}}.",
      basis_other: "{{count, num}} open PRs, as of {{at}}.",
      coverage:
        "A PR whose merge or closing Bitbucket never reported stays open until, after {{inactive}} days without an event, it counts as inactive; alone it never makes a jam. If its last event came before an outage in which Bitbucket sent no data while builds ran, and none since, its state is unknown: it does not count as open. A PR without any event since data began is missing.",
    },
  },
  deploys: {
    title: "How evenly does code reach {{prod}}?",
    fwSpeed: "Speed, secondary",
    cardTitle: "Releases to {{prod}} per week",
    cardSub:
      "Only releases, deploys with a new version; the line is the team's typical week",
    release: "Release",
    releases: "Releases",
    typical: "typical week: {{n}}",
    aria: "Releases to {{prod}} per week: {{parts}}",
    note: "{{resyncs}} do not count. {{firstSeen}} in the first {{days}} days of Argo CD data do not count either: whether they brought a new version is unknown. The typical week is the middle value of the whole weeks in which Argo CD sent data.",
  },
  calendar: {
    cardTitle: "Releases to {{prod}} per day",
    cardSub:
      "Each release on the day of its first deploy; on the right, each weekday's releases per whole day with data",
    none: "no release",
    four: "4 and more",
    noData: "no data",
    weekdayCell_one: "{{perDay}}: {{releases}} on {{count, num}} day",
    weekdayCell_other: "{{perDay}}: {{releases}} on {{count, num}} days",
    weekdayTitle_one:
      "{{day}}: {{releases}} on {{count, num}} whole day with data",
    weekdayTitle_other:
      "{{day}}: {{releases}} on {{count, num}} whole days with data",
    noDataDays_one: "{{count, num}} day without data",
    noDataDays_other: "{{count, num}} days without data",
    perDay: "per whole day with data",
    tableCaption: "Releases to {{prod}} per day; {{noData}}",
    week: "Week",
    days: {
      mon: "Mon",
      tue: "Tue",
      wed: "Wed",
      thu: "Thu",
      fri: "Fri",
      sat: "Sat",
      sun: "Sun",
    },
  },
  mix: {
    feature: "Feature",
    bugfix: "Bugfix",
    hotfix: "Hotfix",
    other: "Other / no prefix",
    title: "What is the team working on?",
    lead: "By the branch's prefix, as a share of the PRs, not of time.",
    fwImpact: "Impact, proxy for “time on new work”",
    cardTitle: "Merged PRs by type",
    cardSub_one: "{{count, num}} PR in the period, without bots",
    cardSub_other: "{{count, num}} PRs in the period, without bots",
    aria: "Work mix: {{parts}}",
    barTitle_one: "{{label}}: {{count, num}} PR, {{share}}",
    barTitle_other: "{{label}}: {{count, num}} PRs, {{share}}",
    untracked: "{{rate}} without a Jira key",
    untrackedText:
      "({{n, num}} of {{total, num}}): key forgotten, or unplanned work?",
  },
  heat: {
    title: "Share of failed builds per repo and week",
    sub: "A red row means: this repo. A red column means: everyone at once, more likely the infrastructure.",
    aria: "Share of failed builds per repo and week, {{kind}}",
    failed_one: "{{failed, num}} of {{count, num}} build failed",
    failed_other: "{{failed, num}} of {{count, num}} builds failed",
    noVerdict: "under {{min}} builds: no verdict",
    none: "no builds",
    zero: "0 %",
    below: "under {{v}}",
    from: "{{v}} or more",
    other: "other repos",
    colRepo: "Repo",
  },
  build: {
    // Searched by the backend too: terms.json.
    kind: terms.en.runKind,
    kindNote: {
      release: "builds the CI reports as a release or hotfix",
      main: "default branch (master or main), no release",
      feature:
        "feature/, feat/, bugfix/, fix/, hotfix/, chore/, refactor/ and PRs' builds",
      other:
        "docs/ and doc/ (often without a build), release/… without a release, nightly builds, other naming schemes",
      unknown: "before the CI reported which kind of build it is",
    },
    prefixes: "Most frequent prefixes",
    noBranch: "no branch in the pipeline name",
    featureMissingTitle: "Feature and bugfix builds: no build recognised",
    featureMissing_one:
      "Recognised are branches starting feature/, feat/, bugfix/, fix/, hotfix/, chore/, refactor/ and PRs' builds. {{count, num}} build on a branch without a known prefix is under “Other branches” (release/, docs/, doc/, nightly builds and bots not counted), likely a feature build of the team.",
    featureMissing_other:
      "Recognised are branches starting feature/, feat/, bugfix/, fix/, hotfix/, chore/, refactor/ and PRs' builds. {{count, num}} builds on branches without a known prefix are under “Other branches” (release/, docs/, doc/, nightly builds and bots not counted), likely the team's feature builds.",
    sparkAria: "Share of successful builds per week, {{kind}}: {{parts}}",
    successful: "successful",
    leadSub: "Share of successful builds per week, {{span}}",
    leadAria: "{{kind}}: share of successful builds per week",
    viewFailed: "View failed builds",
    typicalDuration: "typical successful build, all repos",
    repos_one:
      "Of {{count, num}} repo, {{slower, num}} got slower and {{failing, num}} fails more often than in the previous period",
    repos_other:
      "Of {{count, num}} repos, {{slower, num}} got slower and {{failing, num}} fail more often than in the previous period",
    reposNone: "Repos: no comparison with the previous period",
    redRuns: "in failed builds, of {{h}} CI time",
    waitingTitle_one:
      "Typical value over {{n, num}} of {{count, num}} build: only this one reports when it got a build agent",
    waitingTitle_other:
      "Typical value over {{n, num}} of {{count, num}} builds: only these report when they got a build agent",
    scale: "CW {{kw}} · successful, scale {{low}}–100 %",
    runs_one: "{{count, num}} build",
    runs_other: "{{count, num}} builds",
    noVerdict: " + {{n, num}} without a result",
    outliers_one:
      " · {{count, num}} outlier ({{h}}) not in duration and CI time",
    outliers_other:
      " · {{count, num}} outliers ({{h}}) not in duration and CI time",
    flaky_one:
      "{{count, num}} failed build flaky: succeeded afterwards on the same commit ({{share}} of the failed, {{h}})",
    flaky_other:
      "{{count, num}} failed builds flaky: succeeded afterwards on the same commit ({{share}} of the failed, {{h}})",
    flakyNone: "No failed build succeeded afterwards on the same commit",
    flakyNoRed: "No failed build, so none flaky",
    unjudged_one: " · {{count, num}} build without a commit not judged",
    unjudged_other: " · {{count, num}} builds without a commit not judged",
    flakyRate: "Flaky: {{rate}} of builds with a commit",
    viewFlaky: "View flaky builds →",
    flakyTitle:
      "Flaky: a build fails, a later build of the same pipeline on the same commit succeeds. A lower bound: retries inside a build, commits built once and retries after the period's end are missing. Whether tests or infrastructure failed the data does not show.",
    repoFlaky: "{{n, num}} flaky",
    repoFlakyTitle:
      "{{h}} of it in builds a later build on the same commit made succeed",
    failingMore: "Fails more often",
    failingMoreText: "previous period {{prev}} → now {{rate}} failed",
    slow: "Got slower",
    slowText: "previous period {{prev}} → now {{p50}} ({{factor}}×)",
    reliable: "Got more reliable",
    faster: "Got faster",
    fasterText: "previous period {{prev}} → now {{p50}}",
    fine: "No finding",
    noCompare: "No comparison",
    noCompareNoValue:
      "no comparable builds of this kind in the previous period",
    noCompareIncomplete: "build data of the previous period incomplete",
    noCompareStarted: "{{source}} has sent data only since {{date}}",
    noCompareNotReporting: "{{source}} sends no data",
    noCompareLost: "Bitbucket sent no data from {{from}} to {{to}}",
    noCompareLostOngoing: "Bitbucket has sent no data since {{from}}",
    noCompareLowSample:
      "under {{min}} builds in the period or the previous period",
    fineText: "{{p50}}, {{rate}} failed",
    fineWait: " · {{wait}} waiting, {{build}} building",
    repoWait:
      "Typically {{wait}} waiting for a build agent, {{build}} building",
    group_one:
      "{{count, num}} build from {{repos, num}} repos started {{when}}",
    group_other:
      "{{count, num}} builds from {{repos, num}} repos started {{when}}",
    groupSameDay: "on {{day}} between {{from}} and {{to}}",
    groupSpan: "between {{from}} and {{to}}",
    groupRest:
      ": that points to the infrastructure (build agents gone, a step waiting for input), not to the repos.",
    colPipeline: "Pipeline",
    colKind: "Kind",
    colStart: "Start",
    colDuration: "Duration",
    colWaiting: "Waiting",
    colFactor: "× typical",
    noAgent: "The build does not report when it got a build agent",
    title: "How fast and reliable is the feedback?",
    fwEffectiveness: "Effectiveness, driver",
    dataFrom: "Build data from {{date}}; the weeks before are empty.",
    unattributed_one:
      "{{count, num}} build without a repo: neither its commit nor its pipeline name names one. Counted in the whole team's view, in no project view.",
    unattributed_other:
      "{{count, num}} builds without a repo: neither their commit nor their pipeline name names one. Counted in the whole team's view, in no project view.",
    botRuns_one: "Bot builds: {{count, num}} build, {{h}} of CI time",
    botRuns_other: "Bot builds: {{count, num}} builds, {{h}} of CI time",
    botRunsFailed: ", {{count, num}} of them failed ({{h}})",
    botRunsRest: ". A cost, no finding: in no other number of this section.",
    noRuns: "No finished builds in the period.",
    legend:
      "Successful: SUCCESS (Tekton: Succeeded, Completed). Failed: FAILURE, UNSTABLE or Failed. Without a result (ABORTED, NOT_BUILT): no build that counts, only CI time; a timeout in Jenkins also ends as ABORTED.",
    hotspotsTitle: "Repos that slow down the feedback",
    hotspotsSub:
      "Each repo against its own builds of the same kind in the previous period",
    kindGroup: "Kind of build",
    colRepo: "Repo",
    colWhy: "Why",
    colRed: "Failed CI time",
    viewRuns: "View builds →",
    noneOfKind: "No builds of this kind with a result.",
    slowestKind: "Kind of the longest builds",
    slowestNone: "No repo with enough successful builds of this kind.",
    slowestTitle: "Longest builds",
    slowestSub:
      "By the typical duration of successful builds, outliers aside, from {{min}} of them.",
    colMedian: "Typical",
    colSlowest: "Slowest 10 %",
    colWaitBuild: "Waiting / building",
    colRuns: "Builds",
    noAgentRepo: "None of the builds reports when it got a build agent",
    hotspotsRule:
      "Fails more often: the share of failed builds is at least {{failing}} times the previous period's and {{points}} points above it (with a share already high, half the way to 100 % suffices), with {{failures}} failed builds or more. Got slower: the typical duration is at least {{slow}} times the previous period's. Both from {{min}} builds in the period and the previous period.",
    stuckSub:
      "Builds over {{factor}}× the typical duration of their kind and over {{min}}",
    stuck_one: "1 build got stuck",
    stuck_other: "{{count, num}} builds got stuck",
    stuckRest:
      " in the period. Their time counts in neither duration nor CI time.",
    showLongest: "Show the {{n, num}} longest",
    showAll: "Show builds",
    noOutliers: "No outliers in the period.",
    stuckRule:
      "A repo with at least {{min}} successful builds of its own must also exceed its own typical duration {{factor}}×. Aborted builds still appear.",
    flow: {
      title: "Where the CI hours go",
      sub: "Each kind's CI time by outcome, outliers included{{sep}}band width = hours",
      outcome: {
        succeeded: "Succeeded",
        flaky: "Flaky (succeeded afterwards)",
        failed: "Failed",
        no_verdict: "Without a result",
        outlier: "Outliers",
      },
      tipHours: "CI time",
      tipOfKind: "Share of {{kind}}",
      tipOfAll: "Share of all CI time",
      aria: "CI time from kind of build to outcome: {{parts}}",
      withOutliers: "{{h}} incl. outliers",
      repos: "By repo, across build kinds",
      reposMeta: "hatched: failed (flaky included), outliers aside",
      repoFailed: "{{repo}}: {{h}}, {{failed}} of it failed",
      repoFailedShort: " · {{h}} failed",
      reposOther_one: "{{count, num}} more",
      reposOther_other: "{{count, num}} more",
      reposAria: "CI time by repo: {{parts}}",
      rule: "Failed: FAILURE, UNSTABLE, Failed. Flaky: failed as well, but a later build of the same pipeline succeeded on the same commit. Without a result: ABORTED, NOT_BUILT, Tekton's None, timeouts in Jenkins included. Outliers: {{outliers}} (a repo with enough builds of its own also over its own typical duration). An outlier counts only as an outlier, whatever its result, so the hours here include the outliers the cards above leave out. Each kind's bands show its own split; a node's height only the amount, no comparison between kinds.",
    },
  },
  quiver: {
    aria: "{{kind}}: each repo from the previous period to now, typical duration against the share of failed builds",
    xAxis: "Typical duration (log) →",
    yAxis: "↑ Share failed",
    slower: "▲ ×{{factor}} duration",
    failingMore: "▲ failed {{prev}} → {{rate}}",
    median: "Typical",
    rate: "Share failed",
    runs: "Builds",
    ci: "CI time",
    legend:
      "Arrow: previous period → now; a dot in or at the circle: barely moved · filled circle without a dot: only the typical duration or only the share of failed builds compares · circle area: share of this kind's CI time · red: got slower or fails more often, as below · dashed: no comparison.",
    unplotted_one:
      "{{count, num}} repo of this kind is not drawn: past the list, without a build with a result, or without a typical duration.",
    unplotted_other:
      "{{count, num}} repos of this kind are not drawn: past the list, without a build with a result, or without a typical duration.",
  },
  costs: {
    title: "What do the AI reviews cost?",
    lead: "Spend on the automatic reviews in the period.",
    spend: "Spend",
    spendNote_one: "{{merged}} of it for {{count, num}} merged PR",
    spendNote_other: "{{merged}} of it for {{count, num}} merged PRs",
    promotionNote_one: "{{promotion}} for {{count, num}} promotion review",
    promotionNote_other: "{{promotion}} for {{count, num}} promotion reviews",
    wasted: "Discarded",
    wastedQuestion: "How much went to PRs that were never merged?",
    wastedWhy: "high means: many drafts get reviewed and then discarded",
    perKloc: "Per 1000 changed lines",
    perKlocQuestion: "What does the review of a merged change cost?",
    trendOnly: "read only over time",
    perKlocWhy: "if the value rises, reviews get more expensive per change",
    byProduct: "By project",
    byRepo: "By repo",
    sub: "All reviews in the period, the latest state per PR",
    none: "No noergler reviews in the period.",
    reviewedRepos: "Only repos noergler reviews: {{n, num}} in the period.",
  },
  facts: {
    title: "Data",
    searchLabel: "Search by repo, app, PR or Jira key",
    placeholder: "Repo, app, PR, Jira key …",
    failed: "The single facts could not be loaded; the message is above.",
    tabs: "Facts table",
    tabPRs: "PRs",
    tabDeploys: "Deploys",
    tabRuns: "Builds",
    filtered: "filtered by “{{q}}”",
    newest: "Newest first",
    openFirst:
      "Open ones first, oldest on top, inactive after; then the newest",
    openFor: "open for {{age}}",
    idleFor: "no event for {{idle}}",
    firstOf: " · the first {{limit, num}} of {{count, num}}",
    runningNote: " · rows marked “This week” count in no number",
    noHits: "No hits for “{{q}}”.",
    empty: "No entries in the period.",
    colPR: "PR",
    openPR: "Open the PR in Bitbucket",
    colRepo: "Repo",
    colType: "Type",
    colReview: "To approval",
    colCycle: "To merge",
    colToProd: "to {{prod}}",
    colStatus: "Status",
    colAt: "Time",
    colApp: "Argo CD app",
    colStage: "Stage",
    colRevision: "GitOps commit",
    colNewImages: "New version",
    colCountsAs: "Counts as",
    colPipeline: "Pipeline",
    colRun: "Build",
    colKind: "Kind",
    colCommit: "Commit",
    colDuration: "Duration",
    colImages: "Built versions",
    onProdAt: "On {{prod}} since {{date}},",
    route: {
      compare: "found by the compare link in the release commit.",
      image: "found by the version a build built.",
    },
    atMostTitle:
      "At most: the PR may have reached {{prod}} with an earlier deploy that cannot be tied to PRs.",
    ...terms.en,
  },
  frameworks: {
    title: "Which frameworks riptide covers",
    lead: "Measurable without a survey: two of the five DORA metrics, DX Core 4 in part.",
    row: {
      freq: "Releases to {{prod}} per week",
      lead: "Time from first commit to {{prod}}",
      stages: "Flow by section",
      dsucc: "Successful deploys",
      review: "Time to approval, merged within 24 h",
      touch: "Approval without comment",
      merged: "Merged PRs per week",
      batch: "PR size",
      mix: "Work mix, without a Jira key",
      build: "Build: success, duration, failed builds",
      costs: "Cost of the AI reviews",
      missingCfr: "missing: Change fail rate, Deployment rework rate",
      missingRecovery: "missing: Failed deployment recovery time",
      missingSurvey: "missing: satisfaction, cognitive load, flow state",
    },
    cell: {
      dfThroughput: "Deployment frequency · Throughput",
      speedSecondary: "Speed, secondary",
      velocityApprox: "Flow velocity, approximated",
      cltThroughput: "Change lead time · Throughput",
      effWait: "Efficiency & flow (waiting time)",
      feedback: "Feedback loops",
      cltBreakdown: "Change lead time, broken down",
      effHandoffs: "Efficiency & flow (handoffs, waiting time)",
      flowEffApprox: "Flow efficiency, approximated",
      dsuccNot:
        "not a DORA metric: counts failed deploys, not the change fail rate",
      diffsTeam:
        "Speed measures “diffs per engineer”: riptide counts per team, never per person",
      activity: "Activity",
      flowVelocity: "Flow velocity",
      smallBatches: "Capability “Working in small batches”",
      feedbackReview: "Feedback loops (code review)",
      flowTimeApprox: "Flow time, approximated",
      collaboration: "Communication & collaboration (review quality)",
      impact: "Impact: proxy for “time on new work”, counts PRs, not time",
      distribution:
        "Flow distribution: Feature and Bugfix, without Debt and Risk",
      effectiveness: "Effectiveness: a driver, not the DXI itself",
      feedbackBuild: "Feedback loops (build)",
      instability: "Instability",
      qualityCore: "Quality, core metric",
      throughput: "Throughput",
      qualitySecondary: "Quality, secondary",
      dxiSurvey: "Effectiveness: DXI, survey only",
      satisfactionSurvey: "Satisfaction & well-being, survey only",
      surveyOnly: "survey only",
    },
  },
};

export type Catalog = typeof en;
