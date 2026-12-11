# Changelog

All notable changes to setup-docker will be documented in this file. Each release's section is added
by its release PR (see [RELEASE.md](RELEASE.md)) and becomes its GitHub release notes.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.7.0] - 2026-12-11

### What's Changed
* Set the image digest and refs as step outputs by @mangyau in https://github.com/circleci-functions/setup-docker/pull/30


**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.6.0...v0.7.0

## [0.6.0] - 2026-11-23

### What's Changed
* Log in to Artifact Registry and check that an image starts healthy by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/35


**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.5.0...v0.6.0

## [0.5.0] - 2026-11-19

### What's Changed
* Publish a pre-release from a branch with a pipeline parameter by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/28
* Say to use setup-docker instead of the circleci/docker orb by @mangyau in https://github.com/circleci-functions/setup-docker/pull/29
* Say pre-releases can't be published from main by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/31
* Retry failed downloads for about a minute by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/34

### New Contributors
* @mangyau made their first contribution in https://github.com/circleci-functions/setup-docker/pull/29

**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.4.0...v0.5.0

## [0.4.0] - 2026-10-20

### What's Changed
* Update module golang.org/x/text to v0.41.0 [SECURITY] by @renovate[bot] in https://github.com/circleci-functions/setup-docker/pull/10
* Update module golang.org/x/mod to v0.40.0 [SECURITY] by @renovate[bot] in https://github.com/circleci-functions/setup-docker/pull/9
* Remove build's layer cache in favour of DLC by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/21

### New Contributors
* @renovate[bot] made their first contribution in https://github.com/circleci-functions/setup-docker/pull/10

**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.3.0...v0.4.0

## [0.3.0] - 2026-10-19

### What's Changed
* Build and push images by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/15
* Merge per-platform builds into one multi-platform tag by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/16
* Lint Dockerfiles with hadolint by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/17
* Build Windows container images with the classic builder by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/18


**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.2.0...v0.3.0

## [0.2.0] - 2026-10-16

### What's Changed
* Log in to container registries by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/12
* Run the login and remote Docker smoke checks as acceptance tests by @stiyyagura0901 in https://github.com/circleci-functions/setup-docker/pull/14


**Full Changelog**: https://github.com/circleci-functions/setup-docker/compare/v0.1.0...v0.2.0

## [0.1.0]

First release: installs the Docker CLI, buildx and compose, and optionally dockerize and goss.
