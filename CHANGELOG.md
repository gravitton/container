# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/container/compare/v1.2.0...main)

## [v1.2.0](https://github.com/gravitton/container/compare/v1.1.1...v1.2.0) (2026-12-17)

### Added
- `Array.Snapshot` and `Deque.Snapshot`, which pass the state of a container, a pointer at a time, to a function that hashes, captures or restores it

### Changed
- Require `geometry` v1.27.0

## [v1.1.1](https://github.com/gravitton/container/compare/v1.1.0...v1.1.1) (2026-12-03)

### Changed
- Require `geometry` v1.24.0

## [v1.1.0](https://github.com/gravitton/container/compare/v1.0.2...v1.1.0) (2026-11-22)

### Added
- `Deque`, a double-ended queue on a ring that grows by doubling, used through a pointer

### Changed
- Require `geometry` v1.20.1
- Require `assert` v1.9.0 for the tests

## [v1.0.2](https://github.com/gravitton/container/compare/v1.0.1...v1.0.2) (2026-11-18)

### Changed
- Require `geometry` v1.20.0

## [v1.0.1](https://github.com/gravitton/container/compare/v1.0.0...v1.0.1) (2026-11-06)

### Changed
- Require `geometry` v1.18.0
- CI runs the shared workflow of `gravitton/.github`, adding arm64 and the fused multiply-add check, and can be started by hand

## [v1.0.0](https://github.com/gravitton/container/commits/v1.0.0) (2026-10-27)

### Added
- `Array`, a table of values per index of a size in columns and rows, stored row by row
- `Set`, an immutable sorted set with its set operations
