# ==============================================================================
#  Default
# ==============================================================================

# List all available commands
default:
    @just --list

# ==============================================================================
#  Menuconfig
# ==============================================================================
menuconfig_image_name := "ghcr.io/kyxie/menuconfig:latest"
menuconfig_output_dir := "openwrt"

# Generate OpenWrt .config
menuconfig:
    @mkdir -p {{menuconfig_output_dir}}
    docker run --rm -it \
        -v $(pwd)/{{menuconfig_output_dir}}:/mnt/output \
        {{menuconfig_image_name}} \
        bash -c "cp -f .config /mnt/output/.config 2>/dev/null || true; make menuconfig && cp .config /mnt/output/.config && echo 'Done: .config saved to {{menuconfig_output_dir}}/'"

# Build the FreeKill server image locally from an upstream commit
freekill-build $freekill_commit="b8a2ad48305aea7b55ccca325fcbeb100cb8a01a":
    #!/usr/bin/env bash
    set -euo pipefail
    packages_dir=$(mktemp -d)
    trap 'rm -rf "$packages_dir"' EXIT
    sh freekill/fetch-packages.sh "$packages_dir"
    docker buildx build --load \
        --build-context "upstream-server=https://github.com/Qsgs-Fans/freekill-asio.git#$freekill_commit" \
        --build-context "upstream-packages=$packages_dir" \
        -t freekill:local freekill
