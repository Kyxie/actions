# syntax=docker/dockerfile:1

ARG ALPINE_VERSION=3.24.2

FROM alpine:${ALPINE_VERSION} AS build
WORKDIR /src
RUN apk add --no-cache boost-dev build-base cmake libcbor-dev libgit2-dev \
    nlohmann-json openssl-dev pkgconf readline-dev spdlog-dev sqlite-dev zlib-dev
COPY --from=upstream-server / /src/
RUN cmake -S . -B /build -DCMAKE_BUILD_TYPE=Release \
    && cmake --build /build --parallel 2 \
    && cmake --install /build --prefix /out --strip

FROM --platform=$BUILDPLATFORM alpine:${ALPINE_VERSION} AS packages
RUN apk add --no-cache git sqlite
COPY --from=build /src/packages/init.sql /seed/packages/init.sql
COPY --from=upstream-packages / /seed/packages/
WORKDIR /seed/packages
RUN <<'EOF'
set -eu
sqlite3 packages.db < init.sql
for name in freekill-core utility; do
    revision=$(git -C "$name" rev-parse HEAD)
    sqlite3 packages.db "INSERT INTO packages VALUES ('$name', 'https://gitee.com/Qsgs-Fans/$name', '$revision', 1);"
done
test -s freekill-core/lua/server/rpc/entry.lua
test -s utility/init.lua
EOF

FROM alpine:${ALPINE_VERSION}
RUN apk add --no-cache ca-certificates libcbor libgit2 libstdc++ lua5.4 \
    lua5.4-filesystem lua5.4-socket readline spdlog sqlite-libs \
    && mkdir /data \
    && chown 10001:10001 /data
COPY --from=build /out/bin/freekill-asio /usr/local/bin/freekill-asio
COPY --from=build /src/server/*.sql /usr/share/freekill/server/
COPY --from=build /src/freekill.server.config.json.example /usr/share/freekill/
COPY --from=build /src/LICENSE /usr/share/doc/freekill-asio/LICENSE
COPY --from=packages /seed/packages /usr/share/freekill/packages
COPY --chmod=755 entrypoint.sh /usr/local/bin/freekill-entrypoint
RUN freekill-asio --version && lua5.4 -e 'require("lfs"); require("socket")'

WORKDIR /data
USER 10001:10001
EXPOSE 9527/tcp 9527/udp
ENTRYPOINT ["freekill-entrypoint"]
