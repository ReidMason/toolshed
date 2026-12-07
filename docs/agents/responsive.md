# Responsive standard

- Mobile-first: base classes target the narrowest viewport; add `md:` and wider prefixes on top. The layout switches at `md` (768px).
- 360px is the floor. No page scrolls horizontally at 360px or wider.
- No `<table>` and no wide multi-column grids. Use stacked rows or cards that reflow.
- Interactive controls are at least 44px tall on mobile (`min-h-11`).
- Long names and paths truncate with an ellipsis (`truncate`, `min-w-0` on flex children) and expose the full value via `title` or the detail view. Pre-formatted blocks scroll or wrap inside their own container.
- Menus and dialogs stay inside the viewport. No fixed minimum widths on inputs.

## Browser check

`pnpm --dir web test:e2e` builds the web app and runs Playwright (Chromium) against the real Go binary with in-memory stores, seeded with worst-case long names. It opens every Tool route from the registry, plus Home and NotFound, at 360px and 390px and fails on horizontal overflow or visible interactive elements under 44px. CI runs it. First run needs `pnpm --dir web exec playwright install chromium`.

New Tools are covered automatically. A route that is not yet fixed goes in `web/e2e/skip-list.ts` as `"/route": "#issue reason"`; delete the entry when the route passes.
