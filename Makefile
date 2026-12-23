# This repository is not an OpenWrt package root by itself.
#
# OpenWrt cross-compile helper:
#   ./scripts/openwrt-link.sh link [/mdata/openwrt]
#   ./scripts/openwrt-link.sh enable
#   ./scripts/openwrt-link.sh compile all
#
# Host binary:
#   ./build.sh
#   # or: CGO_ENABLED=0 go build -o koiddns ./cmd
