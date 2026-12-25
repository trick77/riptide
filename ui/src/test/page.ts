// The whole page under test: its API stubbed, its folds found.

import { vi } from "vitest";
import type { AnalysisStatus, Facts, Metrics } from "../api";
import { analysisStatus, facts, metrics } from "./fixtures";

type Answer = Metrics | Facts | AnalysisStatus | Response;

// The sample team's answers: per product and search as the backend
// would compute them.
export function sample(url: URL): Answer {
  const weeks = Number(url.searchParams.get("weeks") ?? 4);
  const product = url.searchParams.get("product");
  if (url.pathname === "/api/facts") {
    const q = url.searchParams.get("q");
    if (q === "portal")
      return facts({
        prs: { count: 1, rows: [facts().prs.rows[2]] },
        deploys: { count: 0, rows: [] },
        runs: { count: 0, rows: [] },
      });
    if (q === "kasse-api:1.1")
      return facts({
        deploys: { count: 5, rows: facts().deploys.rows },
      });
    return facts();
  }
  const m = metrics(weeks);
  if (product === "portal") {
    const empty = metrics(weeks);
    return {
      ...m,
      product: "portal",
      delivery: {
        ...m.delivery,
        frequency: {
          ...m.delivery.frequency,
          releases: 0,
          syncs: 0,
          first_seen: 0,
          resyncs: 0,
          per_week: 0,
          succeeded: 0,
          failed: 0,
          finished: 0,
          success_rate: null,
        },
      },
      build: { ...empty.build, kinds: [] },
      costs: { ...empty.costs, rows: [] },
    };
  }
  return m;
}

// Stubs the page's API and returns the calls as they come in.
export function mockFetch(
  answer: (url: URL, init?: RequestInit) => Answer | Promise<Answer> = sample,
  teams = ["team-a", "team-b"],
) {
  const calls: string[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (raw: string, init?: RequestInit) => {
      calls.push(init?.method === "POST" ? `POST ${raw}` : raw);
      const url = new URL(raw, "http://riptide.test");
      if (url.pathname === "/api/teams")
        return new Response(JSON.stringify({ teams }));
      let a = await answer(url, init);
      if (a instanceof Response) return a;
      // The facts and the assessment answer on their own unless the test
      // says otherwise: most answers send the metrics for every path.
      if (url.pathname === "/api/facts" && !("prs" in a)) a = facts();
      if (url.pathname === "/api/analysis" && !("assessment" in a))
        a = analysisStatus();
      return new Response(JSON.stringify(a));
    }),
  );
  return calls;
}

// The page over m, its assessment, and asking for one, answered by the test.
export const mockAnalysis = (
  answer: (init?: RequestInit) => AnalysisStatus | Response,
  m = metrics(),
) =>
  mockFetch((url, init) =>
    url.pathname === "/api/analysis" ? answer(init) : m,
  );

// An error as the backend words it.
export const refused = (status: number, detail: string) =>
  new Response(JSON.stringify({ detail }), { status });

// A block's fold, open or closed.
export const fold = (block: string) =>
  document.querySelector<HTMLDetailsElement>(`details[data-fold="${block}"]`)!;
