# FreeKill server image

This image builds [freekill-asio](https://github.com/Qsgs-Fans/freekill-asio/releases),
the dedicated server for the [FreeKill client](https://github.com/Qsgs-Fans/FreeKill).
The build pins the server source and the initial `freekill-core` and `utility` packages.

## Build

The `freekill-builder` workflow checks the latest stable freekill-asio release
daily at 06:41 UTC. It builds the commit behind the release tag, checks that the
server starts, then publishes Linux amd64 and arm64 images as
`ghcr.io/kyxie/freekill:vX.Y.Z` and `ghcr.io/kyxie/freekill:latest`.
Scheduled runs skip versions with a cached successful publication record.
Run the workflow manually to rebuild the current release immediately.
Make the GHCR package public if the server should pull the image without signing in.

Run `just freekill-build` from the repository root to build `freekill:local`
from the default commit (release 0.1.17), or pass an upstream commit SHA as
the recipe argument.
The upstream 0.1.17 release still reports 0.1.16 in its startup banner.

## Run

```sh
docker run -dit --init --name freekill --restart unless-stopped \
  -p 9527:9527/tcp -p 9527:9527/udp \
  -v freekill-data:/data ghcr.io/kyxie/freekill:v0.1.17
```

Keep stdin open with `-i` (`stdin_open: true` in Compose). The upstream
admin console stops the server when it receives EOF. With `-t` (`tty: true`
in Compose), use `docker attach freekill` to manage packages and detach with
Ctrl+P, Ctrl+Q.

The volume stores user accounts, game records, installed packages, and
`freekill.server.config.json`. The image seeds the initial packages when the
volume is empty. Manage packages through the server console once the volume is
initialized. For a bind mount, make the data directory writable by UID/GID
10001.

Players use the FreeKill client and connect to the host on TCP port 9527.
UDP on the same port supports server discovery. An HTTP route to the previous
Noname site cannot carry the FreeKill game protocol. Publish TCP 9527 for the
game and UDP 9527 if discovery is needed. Keep the admin HTTP port 9000 on the
container network. See the [upstream hosting guide](https://fkbook-all-in-one.readthedocs.io/zh-cn/latest/for-server-hosts/setup.html)
for server configuration and package management.
