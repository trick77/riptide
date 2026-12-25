// Bits more than one view draws the same: the heading separator, the names
// of the way's sections, what an open PR waits on, the table classes.

import type { TFunction } from "i18next";
import type { LeadChain, Metrics, PRWaiting, StageKey } from "./api";
import { num, stage } from "./format";

// A middot between parts of a heading or title, an en space either side:
// plain spaces read cramped (user). A literal U+2002 trips eslint.
const EN = String.fromCharCode(0x2002);
export const SEP = `${EN}·${EN}`;

// Releases per week, 0 a value as any other. No value while Argo CD does
// not report, or while deploys of no known product may be this one's.
type Frequency = Metrics["delivery"]["frequency"];
export const hasReleaseRate = (f: Frequency) =>
  f.argo_reporting && !f.maybe_unattributed;
export const releaseRate = (f: Frequency) =>
  hasReleaseRate(f) ? num(f.per_week, 1) : "–";

export function stageNames(
  t: TFunction,
  c: LeadChain,
  prod: string,
): Record<StageKey, [string, string]> {
  const pre = c.pre_environment && stage(c.pre_environment);
  return {
    coding: [t("flow.stage.coding"), t("flow.stage.codingDesc")],
    review: [t("flow.stage.review"), t("flow.stage.reviewDesc")],
    merge: [t("flow.stage.merge"), t("flow.stage.mergeDesc")],
    to_pre: [
      t("flow.stage.toPre", { pre }),
      t("flow.stage.toPreDesc", { pre }),
    ],
    to_prod: [
      // Named by where the change lies: on the stage before, or merged.
      pre
        ? t("flow.stage.toProdPre", { pre, prod })
        : t("flow.stage.toProd", { prod }),
      pre
        ? t("flow.stage.toProdDescPre", { pre, prod })
        : t("flow.stage.toProdDesc", { prod }),
    ],
  };
}

// What an open PR waits on, in the order of the wait chain: the author's,
// then the reviewers', then the merge; the draft last.
export const WAITS: readonly PRWaiting[] = [
  "first_review",
  "review",
  "changes",
  "merge",
  "draft",
];

// A wait's colour wherever it shows: the bar fades from the series' token
// at its top to 55 % at its foot, the swatch is the token. A draft is grey,
// its author's, not the team's. Full class names, so Tailwind finds them.
export const WAIT_FILL: Record<PRWaiting, { bar: string; swatch: string }> = {
  first_review: { bar: "from-s1 to-s1/55", swatch: "bg-s1" },
  review: { bar: "from-s3 to-s3/55", swatch: "bg-s3" },
  changes: { bar: "from-s4 to-s4/55", swatch: "bg-s4" },
  merge: { bar: "from-s2 to-s2/55", swatch: "bg-s2" },
  draft: { bar: "from-other to-other/55", swatch: "bg-other" },
};

export const TABLE_HEAD =
  "border-b border-border pb-2 text-[12.5px] font-medium text-muted";
export const TABLE_CELL =
  "border-b border-border-soft py-2 text-[13.5px] tabular-nums";
