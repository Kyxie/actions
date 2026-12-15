#!/bin/sh
set -eu

case "${1:-}" in
    -h|--help|-v|--version) exec freekill-asio "$@" ;;
esac

umask 077
seed=/usr/share/freekill
mkdir -p server

for schema in "$seed"/server/*.sql; do
    cp "$schema" "server/${schema##*/}"
done

if [ ! -e freekill.server.config.json ]; then
    cp "$seed/freekill.server.config.json.example" freekill.server.config.json
fi

if [ ! -d packages ]; then
    mkdir -p .packages-seed
    cp -R "$seed/packages/." .packages-seed/
    mv .packages-seed packages
fi

exec freekill-asio "$@"
