# Change log

All notable changes to the project will be documented in this file. This project adheres to [Semantic Versioning](http://semver.org).

## [1.14.3](https://github.com/launchdarkly/eventsource/compare/v1.14.2...v1.14.3) (2026-11-30)


### Bug Fixes

* Retry backoff no longer stays elevated on busy streams that drop shortly after an event ([#84](https://github.com/launchdarkly/eventsource/issues/84)) ([ad3f7c5](https://github.com/launchdarkly/eventsource/commit/ad3f7c5d0e6c23ff95b40aa288e11eb0999f4e85))

## [1.14.2](https://github.com/launchdarkly/eventsource/compare/v1.14.1...v1.14.2) (2026-10-28)


### Bug Fixes

* Prevent a leaked connection when Restart is called during a pending reconnect ([#82](https://github.com/launchdarkly/eventsource/issues/82)) ([f17bdd9](https://github.com/launchdarkly/eventsource/commit/f17bdd9eb4c30b62e9842f02b7182b92b44dade3))

## [1.14.1](https://github.com/launchdarkly/eventsource/compare/v1.14.0...v1.14.1) (2026-10-07)


### Bug Fixes

* Keep the write error in the chain of Encoder errors ([#81](https://github.com/launchdarkly/eventsource/issues/81)) ([49bd77d](https://github.com/launchdarkly/eventsource/commit/49bd77df9a8c839fe5f7d1f6f89c6ac09a70e8c6))
* **test:** Stop TestServerHandlesLoadsOfPendingTasks deadlocking ([#76](https://github.com/launchdarkly/eventsource/issues/76)) ([d51d9b0](https://github.com/launchdarkly/eventsource/commit/d51d9b0e943d5f1e33e281b8dd260176393ee012))

## [1.14.0](https://github.com/launchdarkly/eventsource/compare/v1.13.0...v1.14.0) (2026-08-18)


### Features

* observe request.Context() as a Subscribe-lifetime cancel signal ([60c4248](https://github.com/launchdarkly/eventsource/commit/60c42489f9d377fd9f8500cb1118838f6edafe76))
* observe request.Context() as a Subscribe-lifetime cancel signal ([#71](https://github.com/launchdarkly/eventsource/issues/71)) ([039d56a](https://github.com/launchdarkly/eventsource/commit/039d56aacf97b8ba96a58c5652aca68eaa6d8b33))

## [1.13.0](https://github.com/launchdarkly/eventsource/compare/v1.12.0...v1.13.0) (2026-08-12)


### Features

* activate retry curves from error handler result ([295ff5f](https://github.com/launchdarkly/eventsource/commit/295ff5f3c968e7795960398f029b08e0d7fca526))
* add named RetryCurve API for switching retry regimes at runtime ([0ef5312](https://github.com/launchdarkly/eventsource/commit/0ef5312bfa9c2994e5caa932aaae9fbf6a3a10db))
* RetryProfile API for switching retry regimes at runtime ([#68](https://github.com/launchdarkly/eventsource/issues/68)) ([c430aec](https://github.com/launchdarkly/eventsource/commit/c430aec753170d2aefc4a74a0421385896700738))


### Bug Fixes

* distinguish unset from explicit-zero on legacy timing options ([ce80a7b](https://github.com/launchdarkly/eventsource/commit/ce80a7b1a1df85242d346852b1b81e85e776432c))
* guard defaultJitterStrategy.applyJitter against zero span ([12f82f7](https://github.com/launchdarkly/eventsource/commit/12f82f76ebdc6915f0a2cbe0d8961b661f04b5cb))

## [1.12.0](https://github.com/launchdarkly/eventsource/compare/v1.11.2...v1.12.0) (2026-08-07)


### Features

* Add ServerTrace instrumentation hooks to the SSE server ([#67](https://github.com/launchdarkly/eventsource/issues/67)) ([f4f9278](https://github.com/launchdarkly/eventsource/commit/f4f92786eb58b4a6aa913eb43673f4bb4348b385))

## [1.11.2](https://github.com/launchdarkly/eventsource/compare/v1.11.1...v1.11.2) (2026-07-29)


### Bug Fixes

* Flush once per replayed batch instead of once per event ([#64](https://github.com/launchdarkly/eventsource/issues/64)) ([e505af0](https://github.com/launchdarkly/eventsource/commit/e505af0f370d0840729c9df8a17e6d032b328f9d))
* unblock Repository producers when a subscriber disconnects mid-replay ([#63](https://github.com/launchdarkly/eventsource/issues/63)) ([1146284](https://github.com/launchdarkly/eventsource/commit/11462841d97198e390de7025d893881afecfd717))

## [1.11.1](https://github.com/launchdarkly/eventsource/compare/v1.11.0...v1.11.1) (2026-07-22)


### Bug Fixes

* prevent stream shutdown deadlock when Close races with event delivery ([1067581](https://github.com/launchdarkly/eventsource/commit/1067581e3157a740f943b8413285601f5f9d1d3f))
* prevent stream shutdown deadlock when Close races with event delivery ([#60](https://github.com/launchdarkly/eventsource/issues/60)) ([c3ddae0](https://github.com/launchdarkly/eventsource/commit/c3ddae0cdbbe219da5f57b56349d3c08b6b5e45a))

## [1.11.0](https://github.com/launchdarkly/eventsource/compare/v1.10.0...v1.11.0) (2025-11-20)


### Features

* Support SSE server with event limited jitter support ([#58](https://github.com/launchdarkly/eventsource/issues/58)) ([7b0f448](https://github.com/launchdarkly/eventsource/commit/7b0f44863bcc9031d384ac03b48bf63c5eb21b5d))


### Bug Fixes

* Bump gopkg.in/yaml.v3 from 3.0.0 to 3.0.1 ([#55](https://github.com/launchdarkly/eventsource/issues/55)) ([7c0d519](https://github.com/launchdarkly/eventsource/commit/7c0d5194ec18f308df575bcee54f269c3d3fa8d8))

## [1.10.0](https://github.com/launchdarkly/eventsource/compare/v1.9.1...v1.10.0) (2025-07-01)


### Features

* Add header support ([#53](https://github.com/launchdarkly/eventsource/issues/53)) ([b3a725f](https://github.com/launchdarkly/eventsource/commit/b3a725fa09fb8fb5e6d4ec76483f278809c7f1f4))

## [1.9.1](https://github.com/launchdarkly/eventsource/compare/v1.9.0...v1.9.1) (2025-06-02)


### Bug Fixes

* Prevent close on a nil channel ([#49](https://github.com/launchdarkly/eventsource/issues/49)) ([efc49c6](https://github.com/launchdarkly/eventsource/commit/efc49c6f67340ffb38fe56341623977749ab75a8))

## [1.9.0](https://github.com/launchdarkly/eventsource/compare/v1.8.0...v1.9.0) (2025-04-21)


### Features

* Include response headers in subscription errors ([#46](https://github.com/launchdarkly/eventsource/issues/46)) ([271f33d](https://github.com/launchdarkly/eventsource/commit/271f33d1c064eb030c62d1a050ca2b6b476fd202))

## [1.8.0](https://github.com/launchdarkly/eventsource/compare/v1.7.1...v1.8.0) (2024-12-19)


### Features

* Add ability to provide dynamic query parameters ([#44](https://github.com/launchdarkly/eventsource/issues/44)) ([efc5d86](https://github.com/launchdarkly/eventsource/commit/efc5d863ff5d4961a76b98c7074a45724ade3cef))

## [1.7.1] - 2022-05-10
### Fixed:
- In the SSE server implementation, removed string concatenation logic that caused writing of large messages to be unnecessarily memory-intensive. (Thanks, [moshegood](https://github.com/launchdarkly/eventsource/pull/35)!)
- The SSE server implementation did not correctly write a message if the data field was empty: it dropped the field entirely, which would cause clients not to read the message.

## [1.7.0] - 2022-01-05
This release includes improvements for SSE spec compliance that do not affect usage in the LaunchDarkly Go SDK, but may be relevant in other use cases.

### Added:
- Each event returned by the client now includes the last event ID that was seen on this stream (if any), rather than only the ID (if any) that was in that particular event. This is a requirement of the SSE spec. For backward compatibility, `Event.Id()` still has the old behavior of returning only the ID for that event; the new behavior is in a new interface method, `EventWithLastID.LastEventID()`. Every event returned by the client implements both `Event` and `EventWithLastID`.

### Changed:
- CI tests now use the latest `v2` release of https://github.com/launchdarkly/sse-contract-tests.

### Fixed:
- The client should discard any `id:` field that contains a null character, as per the SSE spec.

## [1.6.2] - 2020-12-02
### Fixed:
- Removed extra newline from &#34;Reconnecting in...&#34; log message.

## [1.6.1] - 2020-07-23
### Changed:
- `Server.Handler()` now uses the standard `context.Context` mechanism to detect when a request has been cancelled, instead of the deprecated `http.CloseNotifier`.

## [1.6.0] - 2020-07-23
### Added:
- `Server.Unregister` method for removing a `Repository` registration and optionally forcing clients to disconnect.
- `Server.PublishWithAcknowledgement` method for ensuring that an action does not happen until an event has been dispatched.

### Fixed:
- Fixed a race condition in which `Server` might close a channel while another goroutine is trying to write to it. This would happen if you registered a `Repository` that replays events, started a handler, then closed the `Server` while the events were still replaying.
- Improved unit test coverage.

## [1.5.0] - 2020-07-15
### Added:
- `Server.MaxConnTime` is an optional setting to make the `Server` automatically close any stream connection that has stayed open for at least that amount of time. This may be useful in preventing server instances from accumulating too many connections in a load-balanced environment.

## [1.4.3] - 2020-07-07
### Changed:
- The only changes in this release are to the test dependencies, to avoid bringing in unnecessary transitive dependencies such as `go-sdk-common`. Some of the test dependencies are now modules that can only be used in Go 1.13&#43;, which means that the test build for this project only runs in Go 1.13&#43;, but it can still be imported by projects that use older Go versions.

## [1.4.2] - 2020-06-04
### Added:
- Added `go.mod` so this package can be consumed as a module. This does not affect code that is currently consuming it via `go get`, `dep`, or `govendor`.

## [1.4.1] - 2020-03-27
### Fixed:
- An error in the backoff logic added in v1.4.0 could cause a panic after many successive retries, due to the exponential backoff value exceeding `math.MaxInt64` resulting in a negative number being passed to `random.Int63n`.

## [1.4.0] - 2020-03-25
### Added:
- New option `StreamOptionErrorHandler` provides an alternate way to receive errors and control how `Stream` behaves after an error.
- New `Stream` method `Restart()` provides a way to make the stream reconnect at any time even if it has not detected an error, using the same retry semantics (backoff, jitter, etc.) that have already been configured.

## [1.3.0] - 2020-03-24
### Added:
- New option `StreamOptionUseBackoff` allows `Stream` to be configured to use exponential backoff for reconnections. There was existing logic for exponential backoff, but it was not working, so until now the retry delay was always the same; for backward compatibility with that behavior, the default is still to not use backoff.
- The new option `StreamOptionRetryResetInterval` can be used in conjunction with `StreamOptionUseBackoff` to determine when, if ever, the retry delay can be reset to its initial value rather than continuing to decrease.
- New option `StreamOptionUseJitter` tells `Stream` to subtract a pseudo-random amount from the retry delay.
- New option `StreamOptionCanRetryFirstConnection` tells `Stream` that it can retry the initial connection attempt. Previously, a failed initial connection would be considered a permanent failure.

## [1.2.0] - 2019-06-17
### Added:
- `NewDecoderWithOptions` allows creating a `Decoder` with non-default settings; currently the only such setting is `DecoderOptionReadTimeout`. Normally you will not need to create a `Decoder` directly; it is done automatically by `Stream`.
### Fixed:
- Reverted an unintentional change in v1.1.0 to the signature of the exported function `NewDecoder`.

## [1.1.0] - 2018-10-03
### Added:
- It is now possible to specify a read timeout for a stream. If the stream does not receive new data (either events or comments) within this interval, it will emit an error and restart the connection.
- New stream constructor methods `SubscribeWithURL` and `SubscribeWithRequestAndOptions` allow any combination of optional configuration parameters to be specified for a stream: read timeout, initial retry delay, last event ID, HTTP client, logger.

## [1.0.1] - 2018-07-20
### Fixed:
- Avoid trying to to decode non-200 responses which was generating extra error messages.

## [1.0.0] - 2018-06-14
Initial release of this fork.

### Added:
- Added support for Close() method.
