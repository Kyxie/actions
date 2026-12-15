# PostgreSQL image

This directory republishes the official `postgres:17.11-alpine3.24` image as `ghcr.io/kyxie/postgres:17.11-alpine3.24-r1`. The [Dockerfile](Dockerfile) adds no extensions or other changes to the upstream image.

## Build

Run the [`PostgreSQL Image Builder`](../.github/workflows/postgres-builder.yml) workflow manually in GitHub Actions. It publishes the fixed tag for `linux/amd64` and `linux/arm64`. The workflow has no scheduled update checker. Update the Dockerfile base tag and workflow image tag together when selecting a new PostgreSQL release.

For a local build, run:

```sh
docker build -t postgres:local postgres
```

## Deployment

The [shared database stack](../../swarm/stacks/db/stack.yml) uses this image. It defines the data bind mount, password secret, and resource limits. Keep the data directory when replacing the container. See the [Swarm deployment notes](../../swarm/README.md#retire-securo-redis-and-detector) for the migration context and backup guidance.
