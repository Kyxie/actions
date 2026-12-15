#!/bin/sh
set -eu

destination="${1:?Usage: fetch-packages.sh DIRECTORY}"
mkdir -p "$destination"

fetch_package() {
    name="$1"
    revision="$2"
    repository="$destination/$name"
    git init -q "$repository"
    git -C "$repository" remote add origin "https://gitee.com/Qsgs-Fans/$name"
    git -C "$repository" -c http.lowSpeedLimit=1 -c http.lowSpeedTime=60 \
        fetch --depth 1 origin "$revision"
    git -C "$repository" checkout -q -B master FETCH_HEAD
    test "$(git -C "$repository" rev-parse HEAD)" = "$revision"
}

fetch_package freekill-core c5eb7498f49dc0897e599568d22f2cb3cca6e224
fetch_package utility b14e45d9adf67b06bf150f71022e8f1dc0e26116
