# Changelog

All notable changes to this repo are in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the version follows
[Semantic Versioning](https://semver.org/) of the documented API contract.

## [Unreleased]

## [1.0.0] - 2026-12-14

### Added

- `openapi.yaml`: an OpenAPI 3.1 description of `GET /api/search-jobs`.
- `examples/` in curl, JavaScript, Python and Go.
- MIT license for the docs, spec and examples; the job data stays under the Remote First Jobs terms.
- Release notes groups in `.github/release.yml`.

### Changed

- README rewritten from what the endpoint serves: 100 jobs a page, pages 0 to 4, jobs at least 24 hours old,
  responses cached for 10 minutes.

[Unreleased]: https://github.com/remotefirstjobs/remote-jobs-api/compare/v1.0.0...main
[1.0.0]: https://github.com/remotefirstjobs/remote-jobs-api/releases/tag/v1.0.0
