import { useEffect, useRef, type PointerEvent } from "react";

const swipeDistance = 50;

type Handlers = { onPrevious: () => void; onNext: () => void };

export function useSwipeNav({ onPrevious, onNext }: Handlers) {
  const start = useRef<{ x: number; y: number } | null>(null);
  const swiped = useRef(false);
  const latest = useRef({ onPrevious, onNext });
  latest.current = { onPrevious, onNext };

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (event.altKey || event.ctrlKey || event.metaKey || target?.closest("input, textarea, select, [role=dialog]")) return;
      if (event.key === "ArrowLeft") latest.current.onPrevious();
      if (event.key === "ArrowRight") latest.current.onNext();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  return {
    onPointerDown: (event: PointerEvent) => {
      start.current = { x: event.clientX, y: event.clientY };
      swiped.current = false;
    },
    onPointerUp: (event: PointerEvent) => {
      const from = start.current;
      start.current = null;
      if (!from) return;
      const dx = event.clientX - from.x;
      const dy = event.clientY - from.y;
      if (Math.abs(dx) < swipeDistance || Math.abs(dx) < Math.abs(dy) * 1.5) return;
      swiped.current = true;
      if (dx < 0) latest.current.onNext();
      else latest.current.onPrevious();
    },
    // A mouse swipe starting on previously selected text would otherwise become a native drag and cancel the pointer.
    onDragStart: (event: { preventDefault: () => void }) => event.preventDefault(),
    onPointerCancel: () => {
      start.current = null;
    },
    onClickCapture: (event: { preventDefault: () => void; stopPropagation: () => void }) => {
      if (!swiped.current) return;
      swiped.current = false;
      event.preventDefault();
      event.stopPropagation();
    },
  };
}
