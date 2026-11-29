# 📝 Changelog

All notable changes to **beaver-server-open** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Complete open-source documentation (`README.md`, `README_EN.md`, `LICENSE`, `LEGAL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`)

## [3.0.5] - 2026-11-29

### Changed
- Moved `userInfo` and `userSearch` endpoints from `im` domain to `auth` domain
- Added `avatar` to login response and synchronized portal user-info refresh

## [3.0.4] - 2026-11-28

### Changed
- Aligned service version to `3.0.4` and documented optional value-added service boundary

## [3.0.1] - 2026-11-26

### Added
- Standalone single-process `open_api` (`:21900`) hosting Open APIs, developer portal endpoints, digital partner WebSocket, and RocketMQ bot consumer
- Exclusive `beaver_open` schema (`oauth`, `bot`, `digital`, `knowledge`) and default OAuth app initialization (`go run main.go -db`)
- Unified `JwtS2s` (`open:api`) protection and S2S outbound clients to core IM, AI, and Online Docs
