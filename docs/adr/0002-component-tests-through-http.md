# Test through the HTTP entry point with faked external services

Behaviour is tested as component tests: each test builds the real server through its single constructor, drives it over HTTP with `httptest`, and supplies fakes for external systems, such as an in-memory filesystem for the embedded assets. We chose this over unit tests with mocks so internal structure can be refactored without rewriting tests; a test should only break when observable behaviour changes.

## Consequences

- Unit tests are reserved for pure logic with edge cases, such as the percentage calculations in `lib/`.
- There are no React component tests; frontend behaviour lives in pure functions. The one exception is the browser check (Playwright), the sanctioned frontend test seam per `docs/agents/responsive.md`.
- Adapters to real dependencies, once they exist (Postgres, object storage), get integration tests against the real service.
- Tests only cover what is reachable over HTTP, so code that cannot be reached that way is untested rather than mocked.
