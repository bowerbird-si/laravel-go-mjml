# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.1] - 2026-12-30

### Fixed

- Declare the BSD-2-Clause licence of the adapted selector and entity code next to MIT, and ship its
  text in `LICENSES/`. The copyright notice was already in `NOTICE`.

## [0.1.0] - 2026-12-30

### Added

- Compile MJML 5.4.1 templates in Go with validation, in-memory includes and custom components.
- Build Laravel mailables from MJML or plain text with EmailTemplate.
- Render and validate templates from a file or stdin with the mjml command.
