# 📝 Changelog

All notable changes to **beaver-server-call** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Complete open-source documentation (`README.md`, `README_EN.md`, `LICENSE`, `LEGAL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`)

## [3.0.4] - 2026-11-28

### Changed
- Aligned service version to `3.0.4` and documented optional value-added service boundary

## [3.0.1] - 2026-11-26

### Added
- Standalone single-process go-zero call service `call_api` (`:21800`) merging former `call_rpc` orchestration
- LiveKit room/token management and webhook callback handling with `beaver_call` persistence
- Fail-closed `JwtS2s` verification and team-scoped outbound S2S registry
