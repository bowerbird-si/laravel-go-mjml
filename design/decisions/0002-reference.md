# 2. Compare against the pinned compiler

Date: 2026-12-30

## Context

MJML delegates parsing, CSS and formatting to several JavaScript packages. Applications need a Go compiler without a JavaScript runtime. A structural HTML comparison would miss changes to whitespace and conditional comments used by mail clients.

## Decision

Use the official compiler only in isolated development tools. Compare full HTML strings, diagnostic fields and error messages. Replace randomness in both test processes. Compare both generated and real documents. Keep the Go module independent of npm. Record the sample size, validation rule and untested behavior with each result.

## Consequences

The default Go tests can run without fetching the reference compiler. Changing the reference requires a separate replay. Applications that load components from JavaScript configuration must register Go implementations explicitly. Include tests use virtual names so a template cannot authorize a directory on its own.
