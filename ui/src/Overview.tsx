// The page's head: the assessment of the closed weeks (what the numbers
// raise, worded by an LLM where a model is set), then the DORA numbers
// Riptide measures, each against the previous period.

import { useTranslation } from "react-i18next";
import type { Metrics, Query } from "./api";
import { Assessment } from "./Assessment";
import { traceLines } from "./Flow";
import { dur, durParts, fullDate, num, pct, stage } from "./format";
import { gistText } from "./gist";
import { Ranking } from "./Ranking";
import { spreadOf, StripBlock } from "./repostrip";
import { hasReleaseRate, releaseRate } from "./shared";
import type { Tab } from "./state";
import { Strip } from "./strip";
import { BatchTile, MergedTile } from "./Throughput";
import { TileSpark, TrendCard } from "./trends";
import { Direction, Fold, FoldHead, SectionHead, Tile, type Why } from "./ui";

type Props = {
  m: Metrics;
  query: Query;
  onFacts: (tab: Tab, q: string) => void;
  // The blocks the assessment's findings point into.
  onBlocks: (blocks: readonly string[]) => void;
};

export function Overview({ m, query, onFacts, onBlocks }: Props) {
  const { t } = useTranslation();
  const prod = stage(m.delivery.production_stage);
  const freq = m.delivery.frequency;
  const lt = m.delivery.lead_time;
  const c = m.comparison;
  const sinceNote = freq.since
    ? t("overview.sinceNote", { date: fullDate(new Date(freq.since)) }) +
      (freq.low_sample ? t("overview.sinceLow") : "")
    : null;
  const lead = durParts(lt.human.p50);
  // Team-wide counts the backend sends in every view. A product view counts
  // no deploy of an App without a known product: when it shows none, they
  // may be why, and the backend says so (maybe_unattributed). Infrastructure
  // Apps count nowhere; the team view names how many.
  const unattributed = freq.maybe_unattributed
    ? t("overview.freq.unattributed", { count: freq.unattributed })
    : null;
  const infra =
    !m.product && freq.infra > 0 ? (
      <span title={freq.infra_apps.join(", ")}>
        {t("overview.freq.infra", { count: freq.infra })}
      </span>
    ) : null;
  const freqNote = (
    freq.syncs
      ? [t("overview.freq.note", { count: freq.releases }), unattributed, infra]
      : freq.argo_reporting
        ? [
            unattributed ??
              // Every one of them failed: the success tile counts them.
              t(
                freq.finished > 0
                  ? "overview.freq.noneSucceeded"
                  : "overview.freq.noDeploys",
              ),
            infra,
          ]
        : [t("overview.freq.notReporting")]
  )
    .filter((x) => x != null)
    .map((x, i) => (
      <span key={i}>
        {i > 0 && " · "}
        {x}
      </span>
    ));

  const whys: Record<"freq" | "lead" | "dsucc", Why> = {
    freq: {
      means: t("overview.freq.means"),
      watch: t("overview.freq.watch"),
      lever: t("overview.freq.lever"),
      def: t("overview.freq.def", { prod }),
      basis:
        t("overview.freq.basis", {
          releases: t("common.releases", { count: freq.releases }),
          resyncs: t("common.resyncs", { count: freq.resyncs }),
          firstSeen: t("common.firstDeploys", { count: freq.first_seen }),
          syncs: t("common.revisions", { count: freq.syncs }),
        }) +
        (freq.first_releases > 0
          ? t("overview.freq.basisFirst", { count: freq.first_releases })
          : ""),
      filters: [
        t("overview.freq.filterSucceeded"),
        t("overview.freq.filterStage", { prod }),
        t("overview.freq.filterImages"),
        t("overview.freq.filterRevision"),
      ],
      coverage:
        (freq.first_seen > 0
          ? t("overview.freq.coverageFirst", { days: freq.grace_days })
          : t("overview.freq.coverageAll", { days: freq.grace_days })) +
        (freq.infra > 0
          ? t("overview.freq.coverageInfra", {
              count: freq.infra,
              apps: freq.infra_apps.join(", "),
            })
          : "") +
        (freq.unattributed > 0
          ? t("overview.freq.coverageUnattributed", {
              count: freq.unattributed,
            })
          : ""),
    },
    lead: {
      means: t("overview.lead.means"),
      watch: t("overview.lead.watch"),
      lever: t("overview.lead.lever"),
      def: t("overview.lead.def", { prod }),
      basis: t("overview.lead.basis", { count: lt.human.n, prod }),
      filters: [
        t("overview.lead.filterBots"),
        t("overview.freq.filterStage", { prod }),
      ],
      coverage: [
        t("overview.lead.coverage", {
          prod,
          traced: m.coverage.on_prod,
          count: m.coverage.merged,
        }),
        ...traceLines(t, m, prod),
      ].join(" "),
    },
    dsucc: {
      means: t("overview.dsucc.means"),
      watch: t("overview.dsucc.watch"),
      lever: t("overview.dsucc.lever"),
      def: t("overview.dsucc.def", { prod }),
      basis: t("overview.dsucc.basis", {
        count: freq.finished,
        failed: freq.failed,
      }),
      filters: [
        t("overview.dsucc.filterFinished"),
        t("overview.freq.filterStage", { prod }),
      ],
      coverage: t("overview.dsucc.coverage"),
    },
  };
  // A repo on a strip or in the ranking: its PRs in the facts.
  const onRepo = (repo: string) => onFacts("prs", repo);

  return (
    <section id="ueberblick" aria-labelledby="h-ueberblick" className="mt-11">
      {/* The assessment's own headline leads; the section's name is for the
          outline only. */}
      <h3 id="h-ueberblick" className="sr-only">
        {t("overview.title")}
      </h3>
      <div id="einschaetzung">
        <Assessment query={query} m={m} onFacts={onFacts} onBlocks={onBlocks} />
      </div>
      <Strip m={m} />

      <div id="ausliefern" className="mt-[72px]">
        {/* "Typisch" and the one rule for every number below, said once
            here rather than on each tile. */}
        <SectionHead
          id="h-ausliefern"
          title={t("overview.throughput", { prod })}
          lead={`${t("overview.throughputText")} ${t("common.ownHistory")}`}
        />
        <div className="grid grid-cols-[repeat(auto-fit,minmax(300px,1fr))] gap-3">
          <Tile
            label={t("overview.freq.label", { prod })}
            dora={t("overview.freq.dora")}
            question={t("overview.freq.question", { prod })}
            value={releaseRate(freq)}
            unit={hasReleaseRate(freq) ? t("overview.freq.unit") : ""}
            note={freqNote}
            direction={
              <Direction
                arrow="up"
                label={t("overview.freq.direction")}
                why={t("overview.freq.directionWhy")}
              />
            }
            warn={
              sinceNote ??
              (freq.first_seen > 0
                ? t("overview.freq.firstSeen", {
                    count: freq.first_seen,
                    days: freq.grace_days,
                  })
                : undefined)
            }
            compare={{
              change: c.deploy_frequency,
              format: (v) => num(v, 1),
            }}
            why={whys.freq}
            spark={
              <TileSpark
                m={m}
                series="releases"
                label={t("trends.releases", { prod })}
              />
            }
            extra={
              <StripBlock
                s={spreadOf(m, "releases")}
                title={t("repos.strip.releases", { prod })}
                onRepo={onRepo}
              />
            }
          />
          <Tile
            label={t("overview.lead.label", { prod })}
            dora={t("overview.lead.dora")}
            question={t("overview.lead.question", { prod })}
            value={lead.value}
            unit={
              lt.human.p50 == null
                ? ""
                : t("common.typical", { unit: lead.unit })
            }
            note={
              <>
                {lt.human.n > 0
                  ? t("overview.lead.slowest", {
                      p90: dur(lt.human.p90),
                      count: lt.human.n,
                    })
                  : // Traced, but without a known start: the line below
                    // says why there is no time.
                    m.coverage.on_prod === 0 &&
                    t("overview.lead.noHuman", { prod })}
                {/* Of how many merged PRs, and how many are not there yet:
                  the number reads only with its base (owner, 2026-11). */}
                {m.coverage.merged > 0 && (
                  <span className="block">
                    {t("overview.lead.traced", {
                      traced: m.coverage.on_prod,
                      count: m.coverage.merged,
                      prod,
                    })}
                    {/* The traced PRs the time leaves out: no start known. */}
                    {lt.unmeasured > 0 &&
                      ` · ${t("overview.lead.unmeasured", { count: lt.unmeasured })}`}
                    {m.coverage.not_yet > 0 &&
                      ` · ${t("overview.lead.notYet", { count: m.coverage.not_yet, prod })}`}
                  </span>
                )}
              </>
            }
            direction={
              <Direction
                arrow="down"
                label={t("common.shorterBetter")}
                why={t("overview.lead.directionWhy")}
              />
            }
            warn={
              lt.low_sample
                ? t("overview.lead.lowSample", { n: lt.low_sample_n })
                : undefined
            }
            compare={{
              change: c.lead_time,
              format: dur,
            }}
            why={whys.lead}
            extra={
              <StripBlock
                s={spreadOf(m, "to_prod")}
                title={t("repos.strip.toProd", { prod })}
                onRepo={onRepo}
              />
            }
          />
          <Tile
            label={t("overview.dsucc.label")}
            dora={t("overview.dsucc.dora")}
            question={t("overview.dsucc.question")}
            value={pct(freq.success_rate)}
            unit={freq.finished ? t("overview.dsucc.unit") : ""}
            note={t("overview.dsucc.note", {
              failed: freq.failed,
              count: freq.finished,
            })}
            direction={
              <Direction arrow="up" label={t("overview.dsucc.direction")} />
            }
            compare={{
              change: c.deploy_success,
              format: pct,
            }}
            why={whys.dsucc}
          />
        </div>
        <p className="mt-3 mb-0 text-[13px] text-muted">
          {t("overview.instability")}
        </p>

        <Fold
          block="throughput"
          className="mt-6"
          name={t("fold.name.throughput")}
          gist={gistText(m, t, "throughput")}
        >
          <FoldHead title={t("throughput.head")} text={t("throughput.scope")} />
          <div className="grid grid-cols-[repeat(auto-fit,minmax(300px,1fr))] gap-3">
            <MergedTile m={m} onRepo={onRepo} />
            <BatchTile m={m} onRepo={onRepo} />
          </div>
          <TrendCard m={m} />
        </Fold>
        <Fold
          block="repos"
          className="mt-3"
          name={t("repos.head")}
          gist={gistText(m, t, "repos")}
        >
          <p className="m-0 mb-4 max-w-[90ch] text-[13px] text-muted">
            {t("repos.headText")}
          </p>
          <Ranking m={m} onRepo={onRepo} />
        </Fold>
      </div>
    </section>
  );
}
