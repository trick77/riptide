// The page's primitives, in the family's look (almanach, noergler): tokens
// only, through the generated utilities.

import type { TFunction } from "i18next";
import { type ComponentProps, type ReactNode, useContext } from "react";
import { useTranslation } from "react-i18next";
import type { Change } from "./api";
import { FoldsContext } from "./folds";
import { dateTime, fullDate } from "./format";
import { type UiLanguage, setLanguage } from "./i18n";

// The three looks of an action. The accent means "you can act here" and
// nothing else: primary is the one thing to do in its place, go jumps to the
// facts behind a finding, quiet is everything secondary.
export type ButtonLook = "primary" | "go" | "quiet";

const BUTTON: Record<ButtonLook, string> = {
  primary:
    "min-h-9 border-transparent bg-accent-fill px-4 text-[14px] font-medium text-ink not-disabled:hover:bg-accent-strong",
  go: "min-h-9 border-accent bg-transparent px-4 text-[14px] font-medium text-accent-strong not-disabled:hover:bg-accent-dim not-disabled:hover:text-ink",
  quiet:
    "min-h-8 border-border bg-panel px-3 text-[13.5px] text-ink-dim not-disabled:hover:bg-active",
};

// Not printed: on paper there is nothing to press.
export function Button({
  look,
  className = "",
  ...rest
}: ComponentProps<"button"> & { look: ButtonLook }) {
  return (
    <button
      type="button"
      {...rest}
      data-look={look}
      className={`no-print inline-flex items-center gap-2 rounded-ui-sm border py-1 text-left leading-snug disabled:opacity-60 ${BUTTON[look]} ${className}`}
    />
  );
}

// The one form for what stands behind a number: closed on screen, open on
// paper (index.css). The content is always in the page, so the browser's
// search finds it.
export function Disclosure({
  summary,
  children,
  className = "",
}: {
  summary: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <details className={`more min-w-0 ${className}`}>
      <summary className="inline-flex cursor-pointer list-none items-center gap-2 rounded-sm py-0.5 text-[13px] text-muted hover:text-ink [&::-webkit-details-marker]:hidden">
        {summary}
      </summary>
      <div className="mt-2 grid min-w-0 gap-1.5 border-l-2 border-border py-2 pl-3 text-[13px] text-muted [&_b]:font-medium [&_b]:text-ink-dim">
        {children}
      </div>
    </details>
  );
}

// A block of the page folded to one row: its name, its gist in a sentence,
// and the word to open it; the block below. Open or not is the page's
// (FoldsContext), kept by block. The toggle event reports what the browser
// did on its own too (a search in the page opens what it finds).
export function Fold({
  block,
  name,
  gist,
  section,
  className = "",
  children,
}: {
  block: string;
  name: string;
  gist?: ReactNode;
  // A whole section in one fold: the section's id, labelled by the heading,
  // which is in the sections' serif.
  section?: string;
  className?: string;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  const folds = useContext(FoldsContext);
  const open = folds.isOpen(block);
  const heading = section && `h-${section}`;
  const fold = (
    <details
      data-fold={block}
      open={open}
      onToggle={(e) => {
        if (e.currentTarget.open !== open)
          folds.set(block, e.currentTarget.open);
      }}
      className={`min-w-0 rounded-ui-lg border border-border bg-panel ${className}`}
    >
      <summary className="grid cursor-pointer list-none grid-cols-[210px_minmax(0,1fr)_auto] items-baseline gap-x-4 rounded-ui-lg px-5 py-3.5 hover:bg-active [&::-webkit-details-marker]:hidden">
        <h4
          id={heading}
          className={`m-0 text-ink ${section ? "font-serif text-[19px] leading-tight font-medium" : "text-[15px] font-medium"} ${gist ? "" : "col-span-2"}`}
        >
          {name}
        </h4>
        {gist && (
          <span className="text-[14px] text-ink-dim" data-testid="gist">
            {gist}
          </span>
        )}
        {/* The summary itself says open or closed to a screen reader. As
            wide for either word: the sentence beside it keeps its lines. */}
        <span
          aria-hidden="true"
          className="no-print min-w-16 text-right text-[13px] text-muted"
        >
          {open ? t("fold.close") : t("fold.open")}
        </span>
      </summary>
      <div className="min-w-0 px-5 pt-2 pb-5">{children}</div>
    </details>
  );
  if (!section) return fold;
  return (
    <section id={section} aria-labelledby={heading}>
      {fold}
    </section>
  );
}

// One of several parts inside a fold: apart by space, not by a box in the
// box.
export function Part({ children }: { children: ReactNode }) {
  return <div className="mt-8 min-w-0 first:mt-0">{children}</div>;
}

// A framework a section maps to, and the metric of it.
export type Framework = [name: string, metric: string];

function Frameworks({ list }: { list: Framework[] }) {
  const { t } = useTranslation();
  return (
    <ul
      aria-label={t("frameworksLabel")}
      className="m-0 mt-3 flex list-none flex-wrap gap-1.5 p-0"
    >
      {list.map(([name, metric]) => (
        <li key={name + metric}>
          <a
            href="#frameworks"
            className="inline-block rounded-md border border-elevated-border px-2 py-px text-[11.5px] text-ink-dim no-underline hover:bg-active"
          >
            <span className="mr-1 font-medium text-muted">{name}</span>
            {metric}
          </a>
        </li>
      ))}
    </ul>
  );
}

export function SectionHead({
  id,
  title,
  lead,
  frameworks,
}: {
  id: string;
  title: string;
  // One sentence on what the section answers and how to read it.
  lead?: ReactNode;
  frameworks?: Framework[];
}) {
  return (
    <div className="mb-[18px]">
      <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1.5">
        <h3
          id={id}
          className="m-0 font-serif text-[26px] leading-tight font-medium tracking-[-0.01em] text-ink"
        >
          {title}
        </h3>
        {lead && (
          <p className="m-0 max-w-[62ch] text-[14px] text-muted">{lead}</p>
        )}
      </div>
      {frameworks && <Frameworks list={frameworks} />}
    </div>
  );
}

// The head inside a fold: the question the block answers, how to read it,
// and the frameworks it maps to.
export function FoldHead({
  title,
  text,
  frameworks,
}: {
  title: string;
  text?: string;
  frameworks?: Framework[];
}) {
  return (
    <div className="mb-5">
      <h5 className="m-0 font-serif text-[17px] font-medium text-ink">
        {title}
      </h5>
      {text && (
        <p className="m-0 mt-0.5 max-w-[90ch] text-[13px] text-muted">{text}</p>
      )}
      {frameworks && <Frameworks list={frameworks} />}
    </div>
  );
}

// One meaning per colour on every page: green better, red worse (also
// failed, red CI time, a jam), ochre only "read with care" (few cases, a
// data gap, missing).
export const VERDICT_TONE: Record<Exclude<Change["verdict"], "none">, Tone> = {
  better: "ok",
  worse: "fail",
  same: "none",
};

export const VERDICT_INK: Record<Change["verdict"], string> = {
  better: "text-online",
  worse: "text-danger-ink",
  same: "text-muted",
  none: "text-muted",
};

// A number against the previous period, one form on every page: the
// previous value under the number (Delta), the verdict at the foot
// (Compare).
export type CompareProps = {
  change: Change;
  format: (v: number) => string;
};

// The previous value right under a number, in the backend's verdict's
// colour: the colour sits on the change, the number stays ink. A Change or
// an assessment's Fact, both carry prev and verdict.
export function Delta({
  change,
  format,
}: {
  change: Pick<Change, "prev" | "verdict">;
  format: (v: number) => string;
}) {
  const { t } = useTranslation();
  if (change.prev == null) return null;
  return (
    <span
      className={`font-mono text-[12px] tabular-nums ${VERDICT_INK[change.verdict]}`}
    >
      {t("compare.before", { v: format(change.prev) })}
    </span>
  );
}

// Why a number has no comparison, the one cause the backend names, in one
// sentence: its source and dates where it sent them.
export function noCompare(t: TFunction, c: Change): string {
  const source = c.source
    ? t(`overview.assess.source.${c.source}`)
    : t("overview.assess.source.argocd");
  switch (c.reason) {
    case "source_started":
      return c.since
        ? t("compare.source_started", {
            source,
            date: fullDate(new Date(c.since)),
          })
        : t("compare.incomplete");
    case "lost":
      if (!c.from) return t("compare.incomplete");
      return c.to
        ? t("compare.lost", { from: dateTime(c.from), to: dateTime(c.to) })
        : t("compare.lostOngoing", { from: dateTime(c.from) });
    case "not_reporting":
      return t("compare.not_reporting", { source });
    case null:
    case "undirected":
      return t("compare.none");
    default:
      return t(`compare.${c.reason}`);
  }
}

// The foot of a number against the previous period: the backend's verdict,
// or why there is none. The previous value stands under the number
// (Delta), never here again.
export function Compare({ change }: { change: Change }) {
  const { t } = useTranslation();
  if (change.prev == null)
    return (
      <div className="mt-1 border-t border-border-soft pt-2 text-xs text-muted">
        {change.reason === "undirected" ? "" : noCompare(t, change)}
      </div>
    );
  const v = change.verdict;
  return (
    <div className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-1 border-t border-border-soft pt-2 text-[12.5px] text-ink-dim">
      {v !== "none" && <Pill tone={VERDICT_TONE[v]}>{t(`compare.${v}`)}</Pill>}
      {change.reason === "undirected" && (
        <span className="text-muted">{t("compare.undirected")}</span>
      )}
    </div>
  );
}

// The header's language switch: the active language's code behind a
// globe, a click switches to the other. Same markup as ../noergler's.
export function LanguageSwitch() {
  const { t, i18n } = useTranslation();
  const next: UiLanguage = i18n.language === "de" ? "en" : "de";
  return (
    <button
      type="button"
      onClick={() => setLanguage(next)}
      aria-label={t("lang.switch")}
      title={t("lang.switch")}
      className="no-print inline-flex h-8 items-center gap-1.5 rounded-ui-sm border border-border bg-panel px-2.5 text-[12.5px] tracking-[.06em] text-ink-dim hover:bg-active"
    >
      <svg
        aria-hidden="true"
        width="15"
        height="15"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="text-muted"
      >
        <circle cx="12" cy="12" r="9" />
        <path d="M3 12h18" />
        <path d="M12 3a14 14 0 0 1 0 18a14 14 0 0 1 0-18z" />
      </svg>
      {t("lang.code")}
    </button>
  );
}

export function Card({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <div
      className={`min-w-0 rounded-ui-lg border border-border bg-panel px-5 pt-[18px] pb-4 ${className}`}
    >
      {children}
    </div>
  );
}

// A chart's numbers for a screen reader only. A table sizes itself to its
// content whatever sr-only's 1px box says and widens the page; the block
// wrapper clips it. Never put sr-only on the table itself.
export function SrTable({
  caption,
  children,
}: {
  caption: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="sr-only">
      <table>
        <caption>{caption}</caption>
        {children}
      </table>
    </div>
  );
}

export function CardHead({
  title,
  sub,
  right,
}: {
  title: string;
  sub?: ReactNode;
  right?: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1.5">
      <div>
        <div className="text-[15px] font-medium text-ink">{title}</div>
        {sub && <div className="text-[12.5px] text-muted">{sub}</div>}
      </div>
      {right}
    </div>
  );
}

export function WarnLine({ children }: { children: ReactNode }) {
  return (
    <div className="mt-2 flex items-start gap-1.5 text-xs text-ochre">
      <svg
        aria-hidden="true"
        width="14"
        height="14"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="mt-0.5 flex-none"
      >
        <path d="M12 3 2 21h20L12 3z" />
        <path d="M12 10v5" />
        <path d="M12 18h.01" />
      </svg>
      <span>{children}</span>
    </div>
  );
}

// A tile shows its question, the number, the verdict and what qualifies the
// number (warn); the rest is behind its disclosure.
export type TileProps = {
  // The number's name: the tile's accessible name, and the first line
  // behind the disclosure.
  label: string;
  value: string;
  unit?: string;
  note?: ReactNode;
  warn?: ReactNode;
  // The DORA name, or that it is none.
  dora?: string;
  // The question the number answers, in plain words; the tile's head. The
  // label stands in where there is none.
  question?: string;
  // Which way is better, and why; or that there is no better way.
  direction?: ReactNode;
  // The number against the previous period.
  compare?: CompareProps;
  // What the number means and where it comes from.
  why?: Why;
  // A small trend line beside the number, and what follows the note: the
  // number per repo.
  spark?: ReactNode;
  extra?: ReactNode;
};

// A tile's verdict: the pill and the previous value, or why there is no
// comparison. A number without a better way shows its previous value alone.
export function Verdict({ change, format }: CompareProps) {
  const { t } = useTranslation();
  if (change.prev == null)
    return change.reason === "undirected" ? null : (
      <p className="m-0 text-[13px] text-muted">{noCompare(t, change)}</p>
    );
  const v = change.verdict;
  return (
    <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
      {v !== "none" && <Pill tone={VERDICT_TONE[v]}>{t(`compare.${v}`)}</Pill>}
      <Delta change={change} format={format} />
    </div>
  );
}

export function Tile({
  label,
  value,
  unit,
  note,
  warn,
  dora,
  question,
  direction,
  compare,
  why,
  spark,
  extra,
}: TileProps) {
  const { t } = useTranslation();
  // Without a number the note says why: in sight, not behind a click.
  const empty = value === "–";
  return (
    <div
      role="group"
      aria-label={label}
      className="flex min-w-0 flex-col gap-2.5 rounded-ui-lg border border-border bg-panel px-5 pt-[18px] pb-3.5"
    >
      <p className="m-0 text-[14.5px] text-ink-dim">{question ?? label}</p>
      <div className="flex items-center justify-between gap-x-3">
        <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
          <span className="font-serif text-[40px] leading-none text-ink tabular-nums">
            {value}
          </span>
          {unit && <span className="text-[13.5px] text-muted">{unit}</span>}
        </div>
        {spark}
      </div>
      {empty && note && <div className="text-[13px] text-muted">{note}</div>}
      {compare && <Verdict {...compare} />}
      {warn && (
        <div className="-mt-2">
          <WarnLine>{warn}</WarnLine>
        </div>
      )}
      <Disclosure summary={t("tile.details")}>
        <div>
          <b className="block">{label}</b>
          {dora && <span>{dora}</span>}
        </div>
        {!empty && note && <div>{note}</div>}
        {extra}
        {direction && <div>{direction}</div>}
        {compare?.change.prev != null &&
          compare.change.reason === "undirected" && (
            <div>{t("compare.undirected")}</div>
          )}
        {why && <WhyText why={why} />}
      </Disclosure>
    </div>
  );
}

// Direction is a tile's line on which way is better.
export function Direction({
  arrow,
  label,
  why,
}: {
  arrow?: "up" | "down";
  label: string;
  why?: string;
}) {
  return (
    <>
      <span className="font-medium text-ink-dim">
        {arrow === "up" ? "↑ " : arrow === "down" ? "↓ " : ""}
        {label}
      </span>
      {why && <>: {why}</>}
    </>
  );
}

// Why is what one number means and where it comes from: how to read it,
// when to look closer, what moves it (an explanation, never advice: no
// finding stands behind it); then what it counts, from how much, with which
// filters in words, and how complete the data behind it is. No query, table
// or file name: the reader is a team, not riptide's developers.
export type Why = {
  means?: ReactNode;
  watch?: ReactNode;
  lever?: ReactNode;
  def: ReactNode;
  basis: ReactNode;
  filters: string[];
  coverage: ReactNode;
};

function WhyText({ why }: { why: Why }) {
  const { t } = useTranslation();
  const rows: [string, ReactNode][] = [
    [t("why.means"), why.means],
    [t("why.watch"), why.watch],
    [t("common.lever"), why.lever],
    [t("why.def"), why.def],
    [t("why.basis"), why.basis],
    [t("why.filters"), why.filters.join(", ")],
    [t("why.coverage"), why.coverage],
  ];
  return rows
    .filter(([, text]) => text != null)
    .map(([head, text]) => (
      <div key={head}>
        <b className="block">{head}</b>
        <span>{text}</span>
      </div>
    ));
}

export type Tone = "ok" | "warn" | "fail" | "none";

const PILL: Record<Tone, string> = {
  ok: "bg-online/15 text-[#82c491]",
  warn: "bg-ochre-wash text-ochre",
  fail: "bg-danger/15 text-danger-ink",
  none: "bg-elevated text-ink-dim",
};
const DOT: Record<Tone, string> = {
  ok: "bg-online",
  warn: "bg-ochre",
  fail: "bg-danger",
  none: "bg-muted",
};

// dot overrides the tone's dot: a texture for what is counted without a
// verdict (texture-unknown).
export function Pill({
  tone,
  dot,
  children,
}: {
  tone: Tone;
  dot?: string;
  children: ReactNode;
}) {
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-px text-xs font-medium whitespace-nowrap ${PILL[tone]}`}
    >
      <span
        aria-hidden="true"
        className={`size-1.5 rounded-full ${dot ?? DOT[tone]}`}
      />
      {children}
    </span>
  );
}

// A legend entry: the swatch carries identity, the text stays in ink.
export function Swatch({
  className,
  label,
}: {
  className: string;
  label: string;
}) {
  return (
    <span className="inline-flex items-center gap-1.5">
      <span
        aria-hidden="true"
        className={`size-2.5 rounded-[3px] ${className}`}
      />
      {label}
    </span>
  );
}

export function Legend({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-wrap gap-x-3.5 gap-y-1 text-xs text-ink-dim">
      {children}
    </div>
  );
}

export function Note({
  children,
  icon = true,
}: {
  children: ReactNode;
  icon?: boolean;
}) {
  return (
    <div
      role="note"
      className="flex items-start gap-2.5 rounded-ui bg-ochre-wash px-3.5 py-2.5 text-[13px] text-[#e9c48c]"
    >
      {icon && (
        <svg
          aria-hidden="true"
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          className="mt-0.5 flex-none"
        >
          <circle cx="12" cy="12" r="9" />
          <path d="M12 8v5" />
          <path d="M12 16h.01" />
        </svg>
      )}
      <span>{children}</span>
    </div>
  );
}

export function Mono({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  return <span className={`font-mono text-xs ${className}`}>{children}</span>;
}
