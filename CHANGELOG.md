# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.2] - 2026-12-30

### Fixed

- Restore MJML 5.4.1 output for SVG colours, transforms, paths and references, inline CSS,
  raw markup, font links and group widths. Match the CSS error column after template variables.
- Keep source attribution out of package descriptions in Go documentation.

## [0.1.1] - 2026-12-30

### Deprecated

- The `Version` constant, which stays at `0.1.0`. Read the module version from Go's build information
  (`runtime/debug.ReadBuildInfo`) or with `go list -m`. A later breaking release removes it.

### Fixed

- Declare the BSD-2-Clause licence of the adapted selector and entity code next to MIT, and ship its
  text in `LICENSES/`. The copyright notice was already in `NOTICE`.
- `mjml -version` prints the version Go recorded when it built the command.

## [0.1.0] - 2026-12-30

### Added

- Compile MJML 5.4.1 templates in Go with validation, in-memory includes and custom components.
- Build Laravel mailables from MJML or plain text with EmailTemplate.
- Render and validate templates from a file or stdin with the mjml command.
