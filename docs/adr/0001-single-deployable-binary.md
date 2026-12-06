# Ship one Go binary with an embedded frontend, not micro frontends

Toolshed is one application and one deployable: the Go server embeds the built React app and serves the UI and API together. We rejected independently built and deployed tool bundles (micro frontends) and a separate frontend host. Tools are added as folders in one codebase, which keeps self-hosting to a single container and adding a Tool cheap.

## Consequences

- Every frontend change rebuilds and redeploys the whole app; a Tool cannot ship on its own.
- Tools share one dependency set and one release, so they cannot use conflicting library versions.
- Isolation between Tools is enforced by import rules and mount prefixes rather than by build boundaries.
