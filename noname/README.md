# Noname images

This directory builds two images from the same [Noname](https://github.com/libnoname/noname) release.

| Image | Purpose | Container port |
| --- | --- | --- |
| `ghcr.io/kyxie/noname:<upstream-tag>` | Serves the game and its read-only browser file API | 8080 |
| `ghcr.io/kyxie/noname-lobby:<upstream-tag>` | Runs the upstream WebSocket lobby for online rooms | 8082 |

The web image downloads `noname.full.zip` with the release's SHA-256 digest and serves it with the Go server in [web.go](web.go). The lobby image builds `packages/server` from the matching upstream commit. The images contain the game files and do not require a host data directory. The Go server has no built-in authentication.

## Build

The [`noname-builder`](../.github/workflows/noname-builder.yml) workflow checks the latest stable upstream release every six hours. It publishes both images for `linux/amd64` and `linux/arm64` under the upstream tag. A successful publication is recorded so scheduled checks skip that release. Run the workflow manually to rebuild the current release.

The web build requires `NONAME_VERSION` and `NONAME_FULL_SHA256` build arguments. The lobby build also requires a named `upstream` build context containing the matching `packages/server` source. The workflow supplies these inputs.

## Deployment

The [Noname Swarm stack](../../swarm/stacks/noname/stack.yml) pins both images to the same release. Its [deployment notes](../../swarm/README.md#noname) describe the Cloudflare Tunnel routes for the website and `/server` WebSocket endpoint. Access restrictions, if desired, belong at the reverse proxy because the web service does not check user identity.
