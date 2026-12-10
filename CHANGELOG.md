# Changelog

## [0.1.2](https://github.com/impulseframework/workflows/compare/v0.1.1...v0.1.2) (2026-12-10)


### Features

* the Go workflow allows the tests of each package 20 minutes where go test's default allowed 10, and a caller sets the limit (go-test-timeout) ([#10](https://github.com/impulseframework/workflows/issues/10)) ([1c79123](https://github.com/impulseframework/workflows/commit/1c7912344816b4978b18b010f5cba3ccbe004be7))


### Code Upgrade

* **deps:** bump the github-actions group with 2 updates ([#7](https://github.com/impulseframework/workflows/issues/7)) ([301fed9](https://github.com/impulseframework/workflows/commit/301fed995bafe9d688713f81866f10eea52ddc05))
* **deps:** bump the github-actions group with 4 updates ([#8](https://github.com/impulseframework/workflows/issues/8)) ([1a78465](https://github.com/impulseframework/workflows/commit/1a7846599317eaf8b12249f92e4bcb7654ccff58))

## [0.1.1](https://github.com/impulseframework/workflows/compare/v0.1.0...v0.1.1) (2026-11-15)


### Features

* the Go workflow compiles and saves the caches on a push to the base branch without running a test (warm-caches-on-base-branch), and leaves a draft pull request's tests to the ready one (tests-on-draft) ([#4](https://github.com/impulseframework/workflows/issues/4)) ([07bf091](https://github.com/impulseframework/workflows/commit/07bf09140ead2613a2f4329f1619d47086cf1818))
* the Go workflow treats a change that touches only what a release writes as changing no module (skip-release-only-changes), so a release pull request's Go jobs report success without running ([#4](https://github.com/impulseframework/workflows/issues/4)) ([07bf091](https://github.com/impulseframework/workflows/commit/07bf09140ead2613a2f4329f1619d47086cf1818))
* the Go workflow's lint job takes a runner of its own (runs-on-lint) ([#4](https://github.com/impulseframework/workflows/issues/4)) ([07bf091](https://github.com/impulseframework/workflows/commit/07bf09140ead2613a2f4329f1619d47086cf1818))


### Bug Fixes

* the Go workflow's test and lint jobs report each build tag's check when they have nothing to do, where a job skipped whole reported one check for all of them ([#4](https://github.com/impulseframework/workflows/issues/4)) ([07bf091](https://github.com/impulseframework/workflows/commit/07bf09140ead2613a2f4329f1619d47086cf1818))

## 0.1.0 (2026-11-09)


### Features

* the reusable GitHub Actions workflows of the Impulse Framework organization ([#1](https://github.com/impulseframework/workflows/issues/1)) ([9643193](https://github.com/impulseframework/workflows/commit/964319322584bbe62b0cb572d69e0f8b92462eb2))
