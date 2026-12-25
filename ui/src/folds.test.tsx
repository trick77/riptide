import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AnalysisStatus, Gist, GistFact, Metrics } from "./api";
import App from "./App";
import { gistText } from "./gist";
import i18n from "./i18n";
import {
  analysedStatus,
  analysisStatus,
  facts,
  gistFact,
  gists,
  metrics,
} from "./test/fixtures";

const fold = (block: string) =>
  document.querySelector<HTMLDetailsElement>(`details[data-fold="${block}"]`)!;

const summary = (block: string) =>
  fold(block).querySelector<HTMLElement>(":scope > summary")!;

const listing = (...blocks: string[]): AnalysisStatus => {
  const s = analysisStatus();
  return { ...s, layout: { ...s.layout, blocks } };
};

// The page's answers; the assessment's per view.
function mockFetch({
  analysis = () => analysisStatus(),
  m = () => metrics(),
}: {
  analysis?: (url: URL) => AnalysisStatus | Response | Promise<Response>;
  m?: (url: URL) => Metrics;
} = {}) {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (raw: string) => {
      const url = new URL(raw, "http://riptide.test");
      const json = (v: unknown) => new Response(JSON.stringify(v));
      if (url.pathname === "/api/teams")
        return json({ teams: ["team-a", "team-b"] });
      if (url.pathname === "/api/facts") return json(facts());
      if (url.pathname === "/api/analysis") {
        const a = await analysis(url);
        return a instanceof Response ? a : json(a);
      }
      // The page shows a team only its own numbers.
      const data = m(url);
      const team = url.searchParams.get("team") ?? data.meta.team;
      return json({ ...data, meta: { ...data.meta, team } });
    }),
  );
}

const scrollIntoView = Element.prototype.scrollIntoView;
beforeEach(() => {
  window.history.replaceState(null, "", "/");
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  Element.prototype.scrollIntoView = scrollIntoView;
  window.history.replaceState(null, "", "/");
});

// The sentence of a block as the page says it, spaces as typed.
function said(list: Gist[], block: string): string {
  const { container, unmount } = render(
    <p>{gistText({ ...metrics(), gists: list }, i18n.t, block)}</p>,
  );
  const text = container.textContent!.replace(/\s/g, " ");
  unmount();
  return text;
}

describe("gist", () => {
  const DEFAULTS: Record<string, [de: string, en: string]> = {
    throughput: [
      "41 PRs gemerged (vorher 36), typisch 84 geänderte Zeilen pro PR (vorher 190).",
      "41 PRs merged (before 36), typically 84 changed lines per PR (before 190).",
    ],
    repos: [
      "9 Repos, 2 davon auffällig, darunter kasse/kasse-api, kasse/kasse-web.",
      "9 repos, 2 of them standing out, among them kasse/kasse-api, kasse/kasse-web.",
    ],
    flow: [
      "Die meiste Zeit liegt in «Review»: typisch 2.2 Tage (vorher 1.2 Tage).",
      "Most of the time is in “Review”: typically 2.2 days (before 1.2 days).",
    ],
    review: [
      "Ist ein PR bereit, dauert es typisch 1.1 Tage bis zur ersten Freigabe (vorher 14.0 h).",
      "Once a PR is ready, its first approval typically takes 1.1 days (before 14.0 h).",
    ],
    open_prs: [
      "7 PRs offen, 2 davon seit 7 Tagen oder länger.",
      "7 PRs open, 2 of them for 7 days or longer.",
    ],
    build_duration: [
      "Feature- und Bugfix-Builds: typisch 9 min, am längsten in kasse/kasse-batch mit 21 min. Langsamer als in der eigenen Vorperiode: 1 von 6 Repos.",
      "Feature and bugfix builds: typically 9 min, longest in kasse/kasse-batch with 21 min. Slower than in its own previous period: 1 of 6 repos.",
    ],
    build_agents: [
      "Feature- und Bugfix-Builds: typisch 45 s auf einen Build-Agent gewartet (320 Builds), typische Dauer 9 min.",
      "Feature and bugfix builds: typically 45 s waiting for a build agent (320 builds), typical duration 9 min.",
    ],
    build_hotspots: [
      "Feature- und Bugfix-Builds: 2 Repos langsamer oder fehleranfälliger geworden, Anteil an der CI-Zeit fehlgeschlagener Builds 64 %.",
      "Feature and bugfix builds: 2 repos slower or failing more often, share of the CI time in failed builds 64 %.",
    ],
    deploys: [
      "23 Deploys auf PROD, 19 davon mit neuer Version.",
      "23 deploys on PROD, 19 of them with a new version.",
    ],
    mix: [
      "Von den gemergten PRs: 61 % Feature, 27 % Bugfix, 12 % Anderes / ohne Präfix.",
      "Of the merged PRs: 61 % Feature, 27 % Bugfix, 12 % Other / no prefix.",
    ],
    costs: [
      "$212.40 Ausgaben im Zeitraum. Ein gemergter PR kostete im Schnitt $4.85, Promotionen nicht mitgezählt.",
      "$212.40 spent in the period. A merged PR cost $4.85 on average, promotions not counted.",
    ],
    facts: [
      "Jede Zahl bis zur Zeile: 52 PRs, 1'310 Builds und 23 Deploys, samt laufender Woche und offenen PRs.",
      "Every number down to its row: 52 PRs, 1'310 builds and 23 deploys, the running week and open PRs included.",
    ],
  };

  it.each(Object.entries(DEFAULTS))(
    "says %s in both languages",
    async (block, [de, en]) => {
      expect(said(gists(), block)).toBe(de);
      await i18n.changeLanguage("en");
      expect(said(gists(), block)).toBe(en);
    },
  );

  it.each(["de", "en"])(
    "words every block and key there is, in %s",
    async (lng) => {
      await i18n.changeLanguage(lng);
      const f = gistFact;
      const feature = { name: "feature" };
      const keys: [string, string, GistFact[]][] = [
        ...gists().map((g): [string, string, GistFact[]] => [
          g.block,
          "empty",
          [],
        ]),
        [
          "throughput",
          "merged_compared",
          [f("merged", "count", 1, { prev: 3 }), f("batch_size", "lines", 1)],
        ],
        [
          "throughput",
          "no_previous",
          [f("merged", "count", 4), f("batch_size", "lines", 90)],
        ],
        ["throughput", "no_size", [f("merged", "count", 4, { prev: 3 })]],
        ["throughput", "no_size_no_previous", [f("merged", "count", 4)]],
        [
          "repos",
          "none_flagged",
          [f("repos", "count", 4), f("unjudged", "count", 3)],
        ],
        [
          "flow",
          "no_previous",
          [
            f("stage", "seconds", 9000, { name: "merge" }),
            f("prs", "count", 12),
          ],
        ],
        ["flow", "no_prod", [f("merged", "count", 4)]],
        [
          "review",
          "no_previous",
          [f("review_time", "seconds", 9000), f("prs", "count", 12)],
        ],
        [
          "open_prs",
          "none_long",
          [f("open", "count", 1), f("long_days", "days", 7)],
        ],
        [
          "build_duration",
          "no_previous",
          [
            f("duration", "seconds", 540, feature),
            f("slowest", "seconds", 900, { name: "kasse/mono" }),
          ],
        ],
        [
          "build_duration",
          "no_slowest",
          [f("duration", "seconds", 540, feature), f("runs", "count", 5)],
        ],
        ["build_duration", "no_duration", [f("runs", "count", 5, feature)]],
        [
          "build_agents",
          "long_wait",
          [
            f("wait", "seconds", 400, feature),
            f("duration", "seconds", 540, feature),
            f("runs", "count", 5),
          ],
        ],
        [
          "build_hotspots",
          "no_failed_time",
          [f("hotspots", "count", 1, feature)],
        ],
        ["build_hotspots", "none", [f("compared", "count", 5, feature)]],
        ["build_hotspots", "not_compared", [f("runs", "count", 5, feature)]],
        [
          "deploys",
          "maybe_unattributed",
          [f("unattributed", "count", 5, { name: "prod" })],
        ],
        ["deploys", "not_reporting", []],
        ["costs", "no_merged", [f("total", "usd", 5)]],
      ];
      for (const [block, key, list] of keys) {
        const text = said([{ block, key, facts: list }], block);
        // A sentence, every placeholder filled, no catalog key, no marker.
        expect(text, `${block}.${key}`).toMatch(/ .*\.$/);
        expect(text, `${block}.${key}`).not.toMatch(
          /\{\{|\[\[|gist\.|undefined/,
        );
        if (block.startsWith("build_") && key !== "empty")
          expect(text, `${block}.${key}`).toMatch(/^Feature/);
      }
    },
  );

  it("leaves out a previous value there is none of", () => {
    const list = gists({
      throughput: {
        key: "no_previous",
        facts: [
          gistFact("merged", "count", 1),
          gistFact("batch_size", "lines", 1),
        ],
      },
    });
    expect(said(list, "throughput")).toBe(
      "1 PR gemerged, typisch 1 geänderte Zeile pro PR.",
    );
  });

  it("colours a change by the backend's verdict, whatever the numbers say", () => {
    // Fewer lines, called worse: the page does not judge.
    const list = gists({
      throughput: {
        key: "default",
        facts: [
          gistFact("merged", "count", 9, { prev: 9, verdict: "same" }),
          gistFact("batch_size", "lines", 10, { prev: 90, verdict: "worse" }),
        ],
      },
    });
    render(
      <p>{gistText({ ...metrics(), gists: list }, i18n.t, "throughput")}</p>,
    );
    expect(screen.getByText("(vorher 90)")).toHaveClass("text-danger-ink");
    expect(screen.getByText("(vorher 9)")).not.toHaveClass("text-danger-ink");
  });

  it("says nothing for a block or a key it does not know", async () => {
    expect(said([{ block: "new", key: "default", facts: [] }], "new")).toBe("");
    mockFetch({
      m: () => ({
        ...metrics(),
        gists: gists({
          costs: { key: "from_a_newer_backend", facts: [] },
          flow: {
            key: "default",
            facts: [gistFact("stage", "seconds", 9, { name: "newer" })],
          },
        }),
      }),
    });
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    expect(within(summary("costs")).getByRole("heading")).toHaveTextContent(
      "Kosten",
    );
    expect(within(summary("costs")).queryByTestId("gist")).toBeNull();
    expect(within(summary("mix")).getByTestId("gist")).toBeInTheDocument();
    // The section's own lead where the gist has no words.
    expect(
      screen.getByText(i18n.t("flow.lead"), { exact: true }),
    ).toBeInTheDocument();
  });
});

describe("folds", () => {
  it("open what the assessment points into, once it answers", async () => {
    let answer!: (r: Response) => void;
    mockFetch({ analysis: () => new Promise<Response>((r) => (answer = r)) });
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    await waitFor(() => expect(answer).toBeDefined());
    expect(
      [...document.querySelectorAll("details[data-fold]")].filter(
        (d) => (d as HTMLDetailsElement).open,
      ),
    ).toEqual([]);
    // Opened and shut again before the answer: the reader's word stands.
    fireEvent.click(summary("review"));
    await within(summary("review")).findByText("schliessen");
    fireEvent.click(summary("review"));
    await within(summary("review")).findByText("öffnen");
    answer(new Response(JSON.stringify(listing("review", "build_duration"))));
    await waitFor(() => expect(fold("build_duration")).toHaveAttribute("open"));
    expect(fold("review")).not.toHaveAttribute("open");
    expect(fold("costs")).not.toHaveAttribute("open");
  });

  it("keep the reader's toggles over a period, forget them with the team", async () => {
    mockFetch({
      analysis: (url) =>
        url.searchParams.get("team") === "team-b"
          ? listing("mix")
          : url.searchParams.get("weeks") === "12"
            ? listing("review", "deploys")
            : listing("review"),
    });
    render(<App />);
    await waitFor(() => expect(fold("review")).toHaveAttribute("open"));
    fireEvent.click(summary("review"));
    fireEvent.click(summary("costs"));
    await within(summary("costs")).findByText("schliessen");
    await within(summary("review")).findByText("öffnen");

    fireEvent.click(screen.getByRole("button", { name: "12 Wochen" }));
    // The new view's answer is in: what it alone lists has opened.
    await waitFor(() => expect(fold("deploys")).toHaveAttribute("open"));
    expect(fold("costs")).toHaveAttribute("open");
    expect(fold("review")).not.toHaveAttribute("open");

    fireEvent.change(screen.getByLabelText("Team"), {
      target: { value: "team-b" },
    });
    await waitFor(() => expect(fold("mix")).toHaveAttribute("open"));
    expect(fold("costs")).not.toHaveAttribute("open");
    expect(fold("review")).not.toHaveAttribute("open");
  });

  it("take no blocks from a view the reader has left", async () => {
    let late!: (r: Response) => void;
    mockFetch({
      analysis: (url) =>
        url.searchParams.get("team") === "team-b"
          ? listing("mix")
          : new Promise<Response>((r) => (late = r)),
    });
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    await waitFor(() => expect(late).toBeDefined());
    fireEvent.change(screen.getByLabelText("Team"), {
      target: { value: "team-b" },
    });
    await waitFor(() => expect(fold("mix")).toHaveAttribute("open"));
    const answer = new Response(JSON.stringify(listing("costs")));
    const read = vi.spyOn(answer, "json");
    late(answer);
    await waitFor(() => expect(read).toHaveBeenCalled());
    await read.mock.results[0].value;
    expect(fold("costs")).not.toHaveAttribute("open");
    expect(fold("mix")).toHaveAttribute("open");
  });

  it("stay open over a return to a view whose load once failed", async () => {
    const failed = () =>
      new Response(JSON.stringify({ detail: "boom" }), { status: 502 });
    // The 4-week view's loads: the first fails, the later ones wait.
    let loads = 0;
    let answer!: (r: Response) => void;
    mockFetch({
      analysis: (url) => {
        if (url.searchParams.get("weeks") === "12")
          return listing("review", "deploys");
        if (++loads === 1) return failed();
        return new Promise<Response>((r) => (answer = r));
      },
    });
    render(<App />);
    await screen.findByText(/boom/);

    const weeks = (name: string) =>
      fireEvent.click(screen.getByRole("button", { name }));
    weeks("12 Wochen");
    await waitFor(() => expect(fold("deploys")).toHaveAttribute("open"));
    // A fold that shuts and reopens would pass a look at the end alone.
    const shut: string[] = [];
    const watch = new MutationObserver((list) => {
      for (const { target } of list)
        if (!(target as HTMLDetailsElement).open)
          shut.push((target as HTMLElement).dataset.fold!);
    });
    for (const block of ["review", "deploys"])
      watch.observe(fold(block), { attributeFilter: ["open"] });

    weeks("4 Wochen");
    await waitFor(() => expect(loads).toBe(2));
    // Asked again, not failed again: loading, the last view's blocks open.
    expect(await screen.findByTestId("assessment-loading")).toBeInTheDocument();
    expect(screen.queryByText(/boom/)).toBeNull();
    expect(fold("review")).toHaveAttribute("open");
    expect(fold("deploys")).toHaveAttribute("open");
    answer(new Response(JSON.stringify(listing("review", "mix"))));
    await waitFor(() => expect(fold("mix")).toHaveAttribute("open"));
    await waitFor(() => expect(shut).toEqual(["deploys"]));
    expect(fold("review")).toHaveAttribute("open");

    // The same way back, and this time the load does fail: nothing listed.
    weeks("12 Wochen");
    await waitFor(() => expect(fold("deploys")).toHaveAttribute("open"));
    weeks("4 Wochen");
    await waitFor(() => expect(loads).toBe(3));
    answer(failed());
    await screen.findByText(/boom/);
    await waitFor(() => expect(fold("deploys")).not.toHaveAttribute("open"));
    expect(fold("review")).not.toHaveAttribute("open");
    watch.disconnect();
  });

  it("show the kind of build their gist is about, until the reader picks", async () => {
    mockFetch({
      analysis: () => listing("build_hotspots"),
      m: (url) => {
        const m = metrics();
        const [feature, , release] = m.build.hotspots.kinds;
        feature.slowest = feature.repos;
        const row = release.repos[0];
        release.repos = [
          { ...row, repo: "kasse/till", failing_more: true },
          { ...row, repo: "kasse/print", failing_more: true },
        ];
        const of = { name: "release" };
        // Another period's numbers, to see that they are in.
        const hot = url.searchParams.get("weeks") === "12" ? 3 : 2;
        return {
          ...m,
          gists: gists({
            build_hotspots: {
              key: "no_failed_time",
              facts: [gistFact("hotspots", "count", hot, of)],
            },
          }),
        };
      },
    });
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    await waitFor(() => expect(fold("build_hotspots")).toHaveAttribute("open"));
    const pressed = (block: string, group: string) =>
      within(within(fold(block)).getByRole("group", { name: group })).getByRole(
        "button",
        { pressed: true },
      ).textContent;
    expect(
      within(summary("build_hotspots")).getByTestId("gist"),
    ).toHaveTextContent(/^Releases: 2 Repos/);
    expect(pressed("build_hotspots", "Build-Art")).toBe("Releases");
    expect(
      within(fold("build_hotspots")).getAllByText("kasse/till").length,
    ).toBeGreaterThan(0);
    // Each block by its own gist: the durations' is about feature builds.
    const SLOWEST = "Build-Art der längsten Builds";
    expect(pressed("build_duration", SLOWEST)).toBe(
      "Feature- und Bugfix-Builds",
    );

    fireEvent.click(
      within(
        within(fold("build_hotspots")).getByRole("group", {
          name: "Build-Art",
        }),
      ).getByRole("button", { name: "Default-Branch-Builds" }),
    );
    expect(pressed("build_hotspots", "Build-Art")).toBe(
      "Default-Branch-Builds",
    );
    fireEvent.click(screen.getByRole("button", { name: "12 Wochen" }));
    await waitFor(() =>
      expect(
        within(summary("build_hotspots")).getByTestId("gist"),
      ).toHaveTextContent(/^Releases: 3 Repos/),
    );
    expect(pressed("build_hotspots", "Build-Art")).toBe(
      "Default-Branch-Builds",
    );
  });

  it("open for the header's links and any link to them", async () => {
    mockFetch();
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    const nav = screen
      .getAllByRole("link", { name: "Kosten" })
      .find((a) => a.getAttribute("href") === "#kosten")!;
    fireEvent.click(nav);
    expect(fold("costs")).toHaveAttribute("open");
    // The label inside a section's chip, not the link itself.
    fireEvent.click(document.querySelector('a[href="#frameworks"] span')!);
    expect(fold("frameworks")).toHaveAttribute("open");
    // jsdom follows a link later: not into the next step, or the next test.
    await waitFor(() => expect(window.location.hash).toBe("#frameworks"));
    // The address bar and the back button click nothing.
    window.history.replaceState(null, "", "/#deploys");
    fireEvent(window, new HashChangeEvent("hashchange"));
    expect(fold("deploys")).toHaveAttribute("open");
  });

  it("open for the hash the page is loaded with", async () => {
    const into = vi.fn();
    Element.prototype.scrollIntoView = into;
    window.history.replaceState(null, "", "/#review");
    mockFetch();
    render(<App />);
    await waitFor(() => expect(into).toHaveBeenCalled());
    expect(fold("review")).toHaveAttribute("open");
  });

  it("open the facts before a finding's jump scrolls there", async () => {
    const openAt: boolean[] = [];
    Element.prototype.scrollIntoView = function (this: Element) {
      if (this.id === "daten") openAt.push(fold("facts").open);
    };
    mockFetch();
    render(<App />);
    await screen.findByText("Weitere Abschnitte");
    expect(fold("facts")).not.toHaveAttribute("open");
    fireEvent.click(
      screen.getByRole("button", { name: "Fehlgeschlagene Builds ansehen" }),
    );
    expect(openAt).toEqual([true]);
    expect(window.location.search).toBe("?q=Fehlgeschlagen&tab=runs");
  });
});

describe("retro box", () => {
  const show = async (writeText: () => Promise<void>) => {
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });
    mockFetch({ analysis: () => analysedStatus() });
    render(<App />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Als Markdown kopieren" }),
    );
  };

  it("confirms the copy once it is made", async () => {
    await show(() => Promise.resolve());
    expect(await screen.findByText("kopiert")).toBeInTheDocument();
  });

  it("confirms nothing when the browser refuses", async () => {
    const writeText = vi.fn(() => Promise.reject(new Error("denied")));
    await show(writeText);
    // The refusal has reached the page once its own promise is settled.
    await act(async () => {
      await writeText.mock.results[0].value.catch(() => {});
    });
    expect(screen.queryByText("kopiert")).toBeNull();
  });
});
