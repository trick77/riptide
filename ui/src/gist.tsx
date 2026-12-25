// A block's gist in words: which sentence and which numbers are the
// backend's (Metrics.gists), the page formats them and says them.

import type { TFunction } from "i18next";
import { Fragment, type ReactNode } from "react";
import type { GistFact, Metrics, StageKey } from "./api";
import { dur, money, num, partPct, stage } from "./format";
import { stageNames } from "./shared";
import { VERDICT_INK } from "./ui";

// A fact's value; a count, days or lines with their noun, singular for one.
function valueText(t: TFunction, f: GistFact, v: number): string {
  // A number keeps its unit on its line.
  const tied = (s: string) => s.replaceAll(" ", "\u00a0");
  switch (f.unit) {
    case "seconds":
      return tied(dur(v));
    case "share":
      return tied(partPct(v));
    case "usd":
      return money(v);
    default:
      return t(`gist.n.${f.id}`, {
        count: v,
        n: num(v),
        defaultValue: num(v),
      });
  }
}

// What a fact's name says, in the page's words for it; null for a stage of
// the breakdown the page does not know.
function nameText(
  t: TFunction,
  m: Metrics,
  block: string,
  f: GistFact,
): string | null {
  if (!f.name) return "";
  if (block === "flow") {
    const names = stageNames(
      t,
      m.lead_chain,
      stage(m.delivery.production_stage),
    );
    return Object.hasOwn(names, f.name) ? names[f.name as StageKey][0] : null;
  }
  if (block === "mix") return t(`mix.${f.name}`, { defaultValue: f.name });
  if (block === "deploys") return stage(f.name);
  if (block.startsWith("build_") && f.id !== "slowest")
    return t(`build.kind.${f.name}`, { defaultValue: f.name });
  return f.name;
}

// The run kind a build block's sentence is about: in every one of its keys
// the first fact is of that kind. Undefined for a sentence about none.
export function gistKind(m: Metrics, block: string): string | undefined {
  return m.gists.find((x) => x.block === block)?.facts[0]?.name;
}

// The block's sentence, [[id]] in it the fact's previous value in the colour
// of the backend's verdict; null for a block or a key the catalog does not
// know, never its key.
export function gistText(m: Metrics, t: TFunction, block: string): ReactNode {
  const g = m.gists.find((x) => x.block === block);
  if (!g) return null;
  const vars: Record<string, string> = {
    prod: stage(m.delivery.production_stage),
  };
  const repos: string[] = [];
  const shares: string[] = [];
  for (const f of g.facts) {
    const name = nameText(t, m, block, f);
    if (name == null) return null;
    const value = f.value == null ? "–" : valueText(t, f, f.value);
    vars[f.id] = value;
    vars[`${f.id}_name`] = name;
    if (f.id.startsWith("repo_")) repos.push(name);
    if (f.id.startsWith("share_")) shares.push(`${value} ${name}`);
  }
  vars.repo_list = repos.join(", ");
  vars.share_list = shares.join(", ");
  const text: string = t(`gist.${block}.${g.key}`, {
    ...vars,
    defaultValue: "",
  });
  if (!text) return null;
  // Every second part is a marker's id.
  return text.split(/\[\[(\w+)\]\]/).map((part, i) => {
    if (i % 2 === 0) return <Fragment key={i}>{part}</Fragment>;
    const f = g.facts.find((x) => x.id === part);
    if (f?.prev == null) return null;
    return (
      <Fragment key={i}>
        {" "}
        <span className={VERDICT_INK[f.verdict]}>
          ({t("compare.before", { v: prevText(t, f, f.prev) })})
        </span>
      </Fragment>
    );
  });
}

// The previous value without its noun: the sentence has just said it.
function prevText(t: TFunction, f: GistFact, v: number): string {
  return f.unit === "count" || f.unit === "lines" || f.unit === "days"
    ? num(v)
    : valueText(t, f, v);
}
