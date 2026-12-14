# syntax=docker/dockerfile:1

ARG NODE_VERSION=24.21.0

FROM --platform=$BUILDPLATFORM alpine:3.24.2 AS release
ARG NONAME_VERSION
ARG NONAME_FULL_SHA256
ADD --checksum=sha256:${NONAME_FULL_SHA256} https://github.com/libnoname/noname/releases/download/${NONAME_VERSION}/noname.full.zip /tmp/noname.full.zip
RUN unzip -q /tmp/noname.full.zip -d /srv/noname \
    && test -s /srv/noname/index.html \
    && test -d /srv/noname/image \
    && test -d /srv/noname/audio

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.24 AS web-build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY web.go web_test.go ./
RUN go test web.go web_test.go \
    && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /out/noname-web web.go

FROM alpine:3.24.2 AS web
COPY --from=web-build /out/noname-web /usr/local/bin/noname-web
COPY --from=release /srv/noname /srv/noname
USER 65534:65534
EXPOSE 8080
CMD ["noname-web"]

FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-alpine AS lobby-build
ENV CI=true
RUN npm install --global pnpm@10.30.0
WORKDIR /src
COPY --from=upstream /package.json /pnpm-lock.yaml /pnpm-workspace.yaml /tsconfig.json /LICENSE ./
COPY --from=upstream /packages/server ./packages/server
WORKDIR /src/packages/server
RUN pnpm install --frozen-lockfile \
    && pnpm run build \
    && pnpm prune --prod

FROM node:${NODE_VERSION}-alpine AS lobby
ENV NODE_ENV=production
WORKDIR /app
COPY --from=lobby-build /src/LICENSE /usr/share/doc/noname/LICENSE
COPY --from=lobby-build /src/packages/server/dist/cli.cjs ./cli.cjs
COPY --from=lobby-build /src/packages/server/node_modules ./node_modules
USER node
EXPOSE 8082
CMD ["node", "cli.cjs"]
