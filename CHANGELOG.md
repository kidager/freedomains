# Changelog

## [1.1.1](https://github.com/kidager/freedomains/compare/v1.1.0...v1.1.1) (2026-12-25)


### Continuous Integration

* **dependabot:** monthly updates on the second Sunday, grouped ([e5e4e43](https://github.com/kidager/freedomains/commit/e5e4e438b24539617b5ab1c0b44eeb0e8e945caa))

## [1.1.0](https://github.com/kidager/freedomains/compare/v1.0.5...v1.1.0) (2026-12-20)


### Features

* **release:** public install paths with homebrew cask and license ([1ef6d3a](https://github.com/kidager/freedomains/commit/1ef6d3a5e172ae9e344e8d57debb23db189d5c74))

## [1.0.5](https://github.com/kidager/freedomains/compare/v1.0.4...v1.0.5) (2026-12-20)


### Dependencies

* **actions:** bump actions/setup-go from 7.0.0 to 7.1.0 ([973318b](https://github.com/kidager/freedomains/commit/973318b7c62b95ad74f9a58c00441852b608bafd))
* **actions:** bump anchore/sbom-action/download-syft ([2a5b0e2](https://github.com/kidager/freedomains/commit/2a5b0e2c0fd45d2ae9ff46291d043f036794f736))
* **actions:** bump docker/login-action from 4.6.0 to 4.8.0 ([19e4929](https://github.com/kidager/freedomains/commit/19e4929c79720ca7cd6a60edf8eb38857cea4af2))
* **actions:** bump sigstore/cosign-installer from 4.1.2 to 4.1.4 ([313a9d1](https://github.com/kidager/freedomains/commit/313a9d196beb62f87f94e290de25dcc9add4711c))
* **docker:** bump alpine from 3.24 to 3.25 in /infra ([982e6cc](https://github.com/kidager/freedomains/commit/982e6cc87f755f97a38adc86b3b370bfe33a2690))
* **go:** bump github.com/charmbracelet/bubbles from 1.0.0 to 1.0.1 ([8d11b7d](https://github.com/kidager/freedomains/commit/8d11b7de7716fb435519f33a5e439abe4b567b94))
* **go:** bump github.com/charmbracelet/bubbletea from 1.3.10 to 1.3.11 ([ae963da](https://github.com/kidager/freedomains/commit/ae963dac24a627455d57119e0c6233faf7d17cce))
* **go:** bump github.com/charmbracelet/lipgloss from 1.1.0 to 1.1.1 ([3f16e34](https://github.com/kidager/freedomains/commit/3f16e34ceae6864c092954eef6391b43966949f3))
* **go:** bump github.com/golangci/golangci-lint/v2 ([9647348](https://github.com/kidager/freedomains/commit/96473480d45230cbb4bb734c6a069e0396c84d80))

## [1.0.4](https://github.com/kidager/freedomains/compare/v1.0.3...v1.0.4) (2026-12-19)


### Dependencies

* **actions:** bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 ([#30](https://github.com/kidager/freedomains/issues/30)) ([fe82ae5](https://github.com/kidager/freedomains/commit/fe82ae50cdc189a1023317c931ae2b69d8b9b3c9))
* **go:** Go 1.27.5, fixes the standard library vulnerabilities govulncheck reports ([1bba338](https://github.com/kidager/freedomains/commit/1bba338f20428cf7195d49f9f4b56cf4c69306c5))

## [1.0.3](https://github.com/kidager/freedomains/compare/v1.0.2...v1.0.3) (2026-10-12)


### Dependencies

* go 1.27, actions and images, release assets via kidager-bot releases ([5e1838f](https://github.com/kidager/freedomains/commit/5e1838f3a6b8358450e3d88018530e4276aea1a8))
* **go:** go 1.27.2 ([a5d007b](https://github.com/kidager/freedomains/commit/a5d007b3869f2572822b4bfdbd0af62f3033e569))

## [1.0.2](https://github.com/kidager/freedomains/compare/v1.0.1...v1.0.2) (2026-07-21)


### Dependencies

* **actions:** bump codecov/codecov-action from 5.5.2 to 6.0.1 ([cddeb56](https://github.com/kidager/freedomains/commit/cddeb56454512cf78d5a6ac146fa08716f98afcb))
* **actions:** bump docker/setup-buildx-action from 3.12.0 to 4.0.0 ([59d6c79](https://github.com/kidager/freedomains/commit/59d6c79bec97cd6e071fc4318722c6dc6275c459))
* **actions:** bump googleapis/release-please-action from 4.4.0 to 5.0.0 ([344ce17](https://github.com/kidager/freedomains/commit/344ce17ba795483f9bd59248c982e8d6bbdc5583))
* **actions:** bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 ([4e933af](https://github.com/kidager/freedomains/commit/4e933afd4d5e6015ec8cdf637f2155858b966ae6))
* **actions:** bump sigstore/cosign-installer from 4.0.0 to 4.1.2 ([e98d05b](https://github.com/kidager/freedomains/commit/e98d05baed093428ae31e9d27a5c1ee1e3ab0bf6))

## [1.0.1](https://github.com/kidager/freedomains/compare/v1.0.0...v1.0.1) (2026-05-10)


### Bug Fixes

* **lint:** nosec G703/G704 + goconst constants, pin tools via go.mod, deps + action bumps ([968942a](https://github.com/kidager/freedomains/commit/968942a3984ca3c34c5c01b4edb3d219ccedf275))

## 1.0.0 (2026-01-29)


### Features

* initial commit ([455c538](https://github.com/kidager/freedomains/commit/455c538fe3cce7c6d472c3d05b29271ed59317c7))


### Dependencies

* **actions:** bump actions/checkout from 6.0.1 to 6.0.2 ([3e93c1a](https://github.com/kidager/freedomains/commit/3e93c1ac58492abf79d3d87786071d6fd07fae03))
* **actions:** bump anchore/sbom-action from 0.18.0 to 0.22.1 ([7c1a351](https://github.com/kidager/freedomains/commit/7c1a351c1e38818ad58064c9f1c38ee9630fc30d))
* **actions:** bump codecov/codecov-action ([f08c462](https://github.com/kidager/freedomains/commit/f08c46200c88c4c933e70a47e3851409a3d4547b))
