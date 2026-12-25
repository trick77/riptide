// Which of the page's folds stand open. The state lives above the data, by
// block: a reload for another period keeps what the reader opened.

import { createContext, useCallback, useMemo, useState } from "react";

export type Folds = {
  isOpen: (block: string) => boolean;
  set: (block: string, open: boolean) => void;
};

// Without a provider (a section rendered alone) a fold is the browser's own.
export const FoldsContext = createContext<Folds>({
  isOpen: () => false,
  set: () => {},
});

const NONE: readonly string[] = [];

// A block is open when the reader opened it, or the assessment points into
// it and the reader has not closed it. reset forgets both: another team's
// findings and toggles say nothing about this one.
export function useFolds() {
  const [toggled, setToggled] = useState<ReadonlyMap<string, boolean>>(
    new Map(),
  );
  const [listed, setListed] = useState(NONE);
  const set = useCallback(
    (block: string, open: boolean) =>
      setToggled((prev) => new Map(prev).set(block, open)),
    [],
  );
  const reset = useCallback(() => {
    setToggled(new Map());
    setListed(NONE);
  }, []);
  const folds = useMemo<Folds>(
    () => ({ isOpen: (b) => toggled.get(b) ?? listed.includes(b), set }),
    [toggled, listed, set],
  );
  return { folds, setListed, reset };
}

// The section ids whose content is one fold inside them.
const FOLD_OF = new Map([
  ["review", "review"],
  ["deploys", "deploys"],
  ["arbeitsmix", "mix"],
  ["kosten", "costs"],
  ["daten", "facts"],
  ["frameworks", "frameworks"],
]);

// The closed fold a jump to the element of that id would land on or in;
// null where the target is in sight already.
export function closedFoldAt(id: string): string | null {
  const block = FOLD_OF.get(id);
  const el = block
    ? document.querySelector<HTMLDetailsElement>(
        `details[data-fold="${block}"]`,
      )
    : document
        .getElementById(id)
        ?.closest<HTMLDetailsElement>("details[data-fold]");
  return el && !el.open ? (el.dataset.fold ?? null) : null;
}
