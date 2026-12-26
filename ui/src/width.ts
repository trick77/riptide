import { useCallback, useRef, useState } from "react";

// An element's rendered width, kept current: a callback ref, so the
// observer follows the node whenever it mounts, also after renders without
// one. fallback until it is measured, and in jsdom, which lays nothing out;
// an element that measures 0, as inside a closed fold, keeps the last width.
export function useWidth(fallback: number) {
  const [w, setW] = useState(fallback);
  const ro = useRef<ResizeObserver | null>(null);
  const ref = useCallback((el: HTMLDivElement | null) => {
    ro.current?.disconnect();
    ro.current = null;
    if (!el) return;
    const measure = () => {
      if (el.clientWidth > 0) setW(el.clientWidth);
    };
    measure();
    if (typeof ResizeObserver === "undefined") return;
    ro.current = new ResizeObserver(measure);
    ro.current.observe(el);
  }, []);
  return [ref, w] as const;
}
