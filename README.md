# setup-docker

Installs the Docker CLI, the buildx and compose plugins, and optionally dockerize and
goss, for the rest of the job. Subcommands log in to registries (Docker Hub, GHCR, Amazon
ECR, Google Artifact Registry), build and push images, merge multi-platform builds, lint
Dockerfiles, and check that a built image starts healthy.

Use this function instead of the `circleci/docker` orb.

```yaml
version: 2.1

functions:
  setup-docker: github.com/circleci-functions/setup-docker@v0.1.0

jobs:
  test:
    docker:
      - image: cimg/base:current
    steps:
      - checkout
      - setup_remote_docker
      - setup-docker:
          with:
            compose-version: v2.29.7
      - run: docker compose up --abort-on-container-exit

workflows:
  main:
    jobs:
      - test
```

To skip Docker and buildx (already on the image) and add dockerize and goss:

```yaml
      - setup-docker:
          with:
            install-docker: false
            install-buildx: false
            install-dockerize: true
            install-goss: true
```

## Choosing a version

Each `*-version` flag takes an exact version string or `latest`. Left empty, a tool
already on `PATH` is kept as-is; if nothing is installed, the version pinned in this
release is used. An exact match already on `PATH` is kept; a different version is
installed alongside and takes precedence — the image's copy is never removed.

Each release pins one version of each tool. Editors with CircleCI config support show the pinned version in each argument's description.

## How tools reach later steps

Binaries are stored under `~/.cache/setup-docker/<tool>/<version>` and linked into a
directory already on `PATH` (or `install-dir`), so later steps find them by name in
any shell. buildx and compose are written to the Docker CLI plugin directory
(`$DOCKER_CONFIG/cli-plugins`, defaulting to `~/.docker/cli-plugins`), which the Docker
CLI searches automatically; compose is also linked onto `PATH` as `docker-compose`.
Nothing is written to `$BASH_ENV`.

## Verification

Release assets are checked against the checksums each project publishes.
`download.docker.com` publishes no checksums for the Docker CLI, so only the pinned
default Docker version is verified (its checksums ship with this function); any other
Docker CLI version is downloaded over HTTPS with a warning.

## Logging in

Use `setup-docker/login` to authenticate with a container registry after installing Docker.

**Docker Hub** (default env names):

```yaml
      - setup-docker/login
```

**GitHub Container Registry** with custom env names:

```yaml
      - setup-docker/login:
          with:
            registry: ghcr.io
            username-env: GHCR_USER
            password-env: GHCR_TOKEN
```

**Amazon ECR** after a step that sets up AWS credentials (no username or password needed):

```yaml
      - setup-docker/login:
          with:
            registry: 123456789012.dkr.ecr.us-east-1.amazonaws.com
```

ECR login uses `docker-credential-ecr-login`, which picks up AWS credentials from the
environment automatically. No `DOCKER_LOGIN` or `DOCKER_PASSWORD` are read.

**Google Artifact Registry** (`*-docker.pkg.dev`, and `gcr.io` domains) with a service
account key in `GCLOUD_SERVICE_KEY`, as JSON or base64:

```yaml
      - setup-docker/login:
          with:
            registry: us-docker.pkg.dev
```

Artifact Registry login uses `docker-credential-gcr`, which reads Google Application
Default Credentials whenever Docker needs a token. The key is written to the default
credentials file (`~/.config/gcloud/application_default_credentials.json`), so later steps
push and pull with no extra environment. If `GOOGLE_APPLICATION_CREDENTIALS` is set or that
file already exists, for example from an earlier step using OIDC, the key isn't needed and
the existing credentials are used. Login fails straight away if no token can be had.

### Arguments for `setup-docker/login`

| Argument | Default | Description |
|------|---------|-------------|
| `registry` | `docker.io` | Registry to log in to. |
| `username-env` | `DOCKER_LOGIN` | Name of the environment variable holding the username. |
| `password-env` | `DOCKER_PASSWORD` | Name of the environment variable holding the password or token. |
| `retries` | `3` | Times to retry a failed login, with increasing waits. |
| `credentials-store` | | Store credentials with a credential helper instead of in the Docker config file. |
| `credentials-helper` | | Credential helper to use (`pass` or `osxkeychain`). Empty picks `pass` on Linux and `osxkeychain` on macOS. |
| `credentials-helper-version` | | Credential helper version. Empty installs the pinned version. |
| `install-ecr-helper` | `true` | For Amazon ECR: install the credential helper. Set to `false` to require `docker-credential-ecr-login` on `PATH`. |
| `gcp-key-env` | `GCLOUD_SERVICE_KEY` | For Artifact Registry: name of the environment variable holding a service account key. Not needed if Google credentials are already set up. |

## Remote Docker

With `setup_remote_docker`, this function sets up the Docker client only. The engine
version is controlled by `setup_remote_docker`, not by `docker-version`.

## Arguments

Passed under `with:`.

| Argument | Default | Description |
|------|---------|-------------|
| `install-docker` | `true` | Install the Docker CLI. |
| `install-buildx` | `true` | Install the buildx plugin. |
| `install-compose` | `true` | Install the compose plugin, also on `PATH` as `docker-compose`. |
| `install-dockerize` | `false` | Install dockerize. |
| `install-goss` | `false` | Install goss and dgoss. |
| `docker-version` | | Docker CLI version, or `latest`. Empty keeps the docker on `PATH`, else installs the pinned version. |
| `buildx-version` | | buildx version, or `latest`. Empty keeps an installed buildx, else installs the pinned version. |
| `compose-version` | | compose version, or `latest`. Empty keeps an installed compose, else installs the pinned version. |
| `dockerize-version` | | dockerize version, or `latest`. Empty keeps dockerize on `PATH`, else installs the pinned version. |
| `goss-version` | | goss version, or `latest`. Empty keeps goss on `PATH`, else installs the pinned version. |
| `install-dir` | | Link binaries into this directory instead of one already on `PATH`. |

## Building and pushing

Use `setup-docker/build` after `setup-docker` (or `setup-docker/login` for authenticated
registries) to build and push images with buildx.

**Docker Hub after login:**

```yaml
      - setup-docker/login
      - setup-docker/build:
          with:
            image: myorg/app
            tags: latest
            push: true
```

**Artifact Registry with BuildKit secrets:**

```yaml
      - setup-docker/login:
          with:
            registry: us-docker.pkg.dev
      - setup-docker/build:
          with:
            image: us-docker.pkg.dev/my-project/my-repo/app
            tags: ${CIRCLE_SHA1}
            secret-envs: NPM_TOKEN
            push: true
```

The Dockerfile reads the secret with `RUN --mount=type=secret,id=NPM_TOKEN`; it isn't
stored in the image.

**GHCR multi-arch:**

```yaml
      - setup-docker/build:
          with:
            image: ghcr.io/myorg/app
            tags: latest
            platforms: linux/amd64,linux/arm64
            push: true
```

**Caching between jobs:** turn on Docker Layer Caching (DLC). `build` uses a builder
named `setup-docker`, which DLC keeps between jobs, so BuildKit starts with the previous
job's layers:

```yaml
      - setup_remote_docker:
          docker_layer_caching: true
      - setup-docker/build:
          with:
            image: myorg/app
            tags: latest
```

On a `machine` executor, set `docker_layer_caching: true` under `machine`. To keep the
cache in a registry instead, use `cache-from` and `cache-to`:

```yaml
      - setup-docker/build:
          with:
            image: myorg/app
            tags: latest
            cache-from: type=registry,ref=myorg/app:cache
            cache-to: type=registry,ref=myorg/app:cache,mode=max
            push: true
```

**Check, SBOM, push-by-digest, and build-args:**

```yaml
      - setup-docker/build:
          with:
            image: myorg/app
            tags: latest
            check: true
            sbom: true
            sbom-file: /tmp/sbom.json
            push-by-digest: true
            digest-file: /tmp/digest.txt
            build-args: |
              APP_VERSION=1.2.3
              BUILD_DATE=2025-01-01
```

### Arguments for `setup-docker/build`

| Argument | Default | Description |
|---|---|---|
| `image` | (required) | Image to build, e.g. `myorg/app` or `ghcr.io/org/app`. |
| `registry` | `docker.io` | Registry prefixed to image when image names no registry. |
| `tags` | | Tags, comma or newline separated. Empty uses `$CIRCLE_SHA1`. |
| `dockerfile` | | Path to the Dockerfile. Empty uses the `Dockerfile` in `context`. |
| `context` | `.` | Build context directory. |
| `target` | | Build stage to stop at. |
| `platforms` | | Target platforms, comma separated, e.g. `linux/amd64,linux/arm64`. |
| `push` | | Push the image after building. Without `push` or `push-by-digest`, the `digest` and `digest-ref` outputs are not set. |
| `load` | `auto` | Load into the Docker engine. `auto` loads single-platform non-push builds. |
| `build-args` | | Build arguments, one `KEY=VALUE` per line. |
| `labels` | | Image labels, one `KEY=VALUE` per line. |
| `secret-envs` | | Build secrets from env vars, comma or newline separated. |
| `pull` | | Always pull newer base images. |
| `no-cache` | | Disable Docker's build cache. |
| `cache-from` | | Extra cache sources, whitespace separated. |
| `cache-to` | | Extra cache destinations, whitespace separated. |
| `provenance` | | Attach a provenance attestation. |
| `sbom` | | Attach an SBOM attestation. Needs `push` or `sbom-file`. |
| `sbom-file` | | Also write the SBOM (SPDX JSON) to this path. |
| `check` | | Run Dockerfile build checks first. Warnings are printed; errors fail the build. |
| `check-warnings-as-errors` | | With `check`, fail on warnings too. |
| `push-by-digest` | | Push the image by digest without applying tags; write the digest to `digest-file`. Sets `digest` and `digest-ref`, and no `image-refs`. |
| `digest-file` | | Write the image digest to this path, whether or not the image is pushed. |
| `buildkitd-config` | | Path to a `buildkitd.toml`, e.g. for a registry mirror or plain HTTP. |
| `extra-args` | | Extra `docker buildx build` arguments. |
| `retries` | `3` | Times to retry a build that fails while pushing. |

### Platform note

On Windows executors, `build` builds Windows container images with Docker's classic
builder. The following arguments are not available on Windows: `platforms`, `cache-from`,
`cache-to`, `sbom`, `sbom-file`, `provenance`, `secret-envs`, `check`, `push-by-digest`,
`buildkitd-config`, and `load=false`. `digest-file` needs `push`, and `digest` and
`digest-ref` are set only when the image is pushed.

For Linux images, use a docker executor with `setup_remote_docker`, a machine executor,
or point `DOCKER_HOST` at a Linux daemon. macOS jobs also need `DOCKER_HOST`.

For multi-platform builds, `build` registers QEMU binfmt handlers for foreign platforms
and removes them after the build. Handlers that were already registered before the build
are left untouched.

## Merging per-platform builds

`setup-docker/merge` combines per-platform images that were each pushed by digest into
one multi-arch manifest index. This lets each architecture build natively in its own
job, then a final job publishes a single tag that works everywhere.

```yaml
version: 2.1

functions:
  setup-docker: github.com/circleci-functions/setup-docker@v0.1.0

jobs:
  build-amd64:
    machine:
      image: ubuntu-2404:current
    steps:
      - checkout
      - setup-docker/build:
          with:
            image: myorg/app
            platforms: linux/amd64
            push-by-digest: true
            digest-file: digests/amd64
      - persist_to_workspace:
          root: .
          paths: [digests]

  build-arm64:
    machine:
      image: ubuntu-2404:current
    resource_class: arm.medium
    steps:
      - checkout
      - setup-docker/build:
          with:
            image: myorg/app
            platforms: linux/arm64
            push-by-digest: true
            digest-file: digests/arm64
      - persist_to_workspace:
          root: .
          paths: [digests]

  merge:
    docker:
      - image: cimg/base:stable
    steps:
      - attach_workspace:
          at: .
      - setup-docker/login
      - setup-docker/merge:
          with:
            image: myorg/app
            tags: latest,1.2.3

workflows:
  main:
    jobs:
      - build-amd64
      - build-arm64
      - merge:
          requires: [build-amd64, build-arm64]
```

The merge job needs no Docker daemon (`setup_remote_docker` is not required).

### Arguments for `setup-docker/merge`

| Argument | Default | Description |
|------|---------|-------------|
| `image` | | Image to publish, e.g. `myorg/app` or `ghcr.io/org/app`. Required. |
| `registry` | `docker.io` | Registry prefixed to image when image names no registry. |
| `tags` | | Tags, comma or newline separated. Empty uses `$CIRCLE_SHA1`. |
| `digests-dir` | `digests` | Directory of digest files written by build with `push-by-digest`. |
| `digest-file` | | Write the digest of the merged image to this path. |
| `retries` | `3` | Times to retry a failed merge. |

## Outputs

`build` and `merge` set these outputs for later steps in the job:

| Output | Type | Set by | Description |
|---|---|---|---|
| `digest` | string | `build`, `merge` | Digest of the pushed image, e.g. `sha256:...`. |
| `digest-ref` | string | `build`, `merge` | The pushed image as `<repository>@<digest>`, e.g. `docker.io/myorg/app@sha256:...`. The repository is the image with the registry applied and lowercased, without a tag. |
| `image-refs` | list | `build`, `merge` | The image references that were tagged, e.g. `docker.io/myorg/app:latest`. |

When each output is set:

- `build` sets `digest` and `digest-ref` only when it pushes the image, with `push` or `push-by-digest`. A build that only loads the image locally sets neither. `digest-file` is written whether or not the image is pushed.
- `merge` always pushes, so it always sets `digest` and `digest-ref`. The repository in `digest-ref` is the merged image's.
- `build` sets `image-refs` to the tags it applied. With `push-by-digest` no tag is applied, so `image-refs` is not set.
- `image-refs` is a list, so read one item with an index, e.g. `${{ steps.build.outputs.image-refs[0] }}`. Reading the whole list fails.

Give the step an `id`, then read an output in a later step with
`${{ steps.<id>.outputs.<name> }}`. This copies the pushed image to another tag by digest:

```yaml
      - setup-docker/build:
          id: build
          with:
            image: myorg/app
            tags: latest
            push: true
      - run: docker buildx imagetools create -t myorg/app:stable ${{ steps.build.outputs.digest-ref }}
```

## Checking a built image's health

`setup-docker/health` starts an image, waits until it's healthy, and removes the
container. With `path`, it waits for that HTTP endpoint to answer with a 2xx. Without
`path`, it waits for the image's `HEALTHCHECK`. It fails if the container exits first or
isn't healthy within `timeout`, and prints the container's last 100 log lines.

```yaml
      - setup-docker/build:
          with:
            image: myorg/api
            tags: test
      - setup-docker/health:
          with:
            image: myorg/api:test
            port: 8080
            path: /healthz
            env: |
              APP_ENV=ci
            pass-env: DATABASE_URL,API_KEY
```

Values named in `pass-env` are read from the job's environment and never appear on the
command line, so use it for secrets.

The endpoint is checked from a small container (`probe-image`) that shares the app
container's network, so no ports are published and it works the same with
`setup_remote_docker`, where the job can't reach the engine's ports.
Without `path`, it polls the `HEALTHCHECK` every 2 seconds rather than at the image's own
interval. Linux and macOS executors only.

### Arguments for `setup-docker/health`

| Argument | Default | Description |
|------|---------|-------------|
| `image` | (required) | Image to run, e.g. `myorg/app:test`. Pulled if it isn't in the Docker engine. |
| `port` | `8080` | Container port the health endpoint listens on. |
| `path` | | HTTP path to check, e.g. `/healthz`. Empty waits for the image's `HEALTHCHECK`. |
| `env` | | Environment variables for the container, one `KEY=VALUE` per line. |
| `pass-env` | | Names of job environment variables to pass to the container, comma or newline separated. |
| `timeout` | `60` | Seconds to wait for the container to be healthy. |
| `command` | | Command to run instead of the image's `CMD`. |
| `run-args` | | Extra `docker run` arguments, e.g. `--network my-net`. |
| `probe-image` | pinned `busybox` | Image with `wget` that checks the endpoint. Override it to use a mirror. |

## Linting Dockerfiles

Use `setup-docker/lint` to lint Dockerfiles with [hadolint](https://github.com/hadolint/hadolint).
Results can be collected for the Test Summary tab via `store_test_results`.

```yaml
      - setup-docker/lint:
          with:
            dockerfiles: Dockerfile
            failure-threshold: warning
            ignore-rules: DL3008,SC2086
            trusted-registries: docker.io
            results-file: test-results/hadolint.xml
      - store_test_results:
          path: test-results
```

### Arguments for `setup-docker/lint`

| Argument | Default | Description |
|------|---------|-------------|
| `dockerfiles` | `Dockerfile` | Dockerfiles to lint, newline or colon separated (semicolon on Windows). |
| `failure-threshold` | `info` | Fail on findings at or above this level: `error`, `warning`, `info`, `style`, `ignore`, `none`. As in hadolint, `style`, `ignore` and `none` fail on any finding. |
| `ignore-rules` | | Rules to ignore, comma separated, e.g. `DL3008,SC2086`. |
| `trusted-registries` | | Registries base images may come from, comma separated. Others are reported. |
| `results-file` | | Also write the findings as JUnit XML to this path, for `store_test_results`. |
| `hadolint-version` | | hadolint version, or `latest`. Empty installs the pinned version. |

## Platform support

Linux and macOS on amd64 and arm64. Windows amd64 is supported for the Docker CLI,
buildx, and compose. Docker publishes no Windows arm64 CLI, so only buildx and compose
are available on windows/arm64. On Alpine, the Alpine build of dockerize is used
automatically. dockerize and goss have no Windows builds and return an error if requested
on Windows.

On macOS there is no Docker daemon; the CLI and plugins install and work, but running
containers requires a remote daemon.
