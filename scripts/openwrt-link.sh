#!/usr/bin/env bash
# Link koiddns + luci-app-koiddns into an OpenWrt build tree for cross-compile.
#
# Usage:
#   ./scripts/openwrt-link.sh link [/path/to/openwrt]
#   ./scripts/openwrt-link.sh status
#   ./scripts/openwrt-link.sh enable
#   ./scripts/openwrt-link.sh compile [koiddns|luci|all]
#   ./scripts/openwrt-link.sh unlink
#
# Env:
#   OPENWRT_DIR   OpenWrt root (default: /mdata/openwrt)
#   JOBS          make -jN (default: nproc)

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OPENWRT_DIR="${OPENWRT_DIR:-/mdata/openwrt}"
JOBS="${JOBS:-$(nproc 2>/dev/null || echo 4)}"

PKG_KOIDDNS_SRC="$ROOT/openwrt/koiddns"
PKG_LUCI_SRC="$ROOT/luci-app-koiddns"

usage() {
	sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'
	exit "${1:-0}"
}

die() { echo "error: $*" >&2; exit 1; }

resolve_openwrt() {
	if [[ $# -ge 1 && -n "${1:-}" && "$1" != -* ]]; then
		OPENWRT_DIR="$1"
	fi
	OPENWRT_DIR="$(cd "$OPENWRT_DIR" 2>/dev/null && pwd)" || die "OpenWrt dir not found: ${OPENWRT_DIR:-}"
	[[ -f "$OPENWRT_DIR/rules.mk" ]] || die "not an OpenWrt tree (missing rules.mk): $OPENWRT_DIR"
	[[ -d "$OPENWRT_DIR/package" ]] || die "missing package/: $OPENWRT_DIR"
	[[ -f "$OPENWRT_DIR/feeds/packages/lang/golang/golang-package.mk" ]] || \
		die "golang-package.mk missing; run: cd $OPENWRT_DIR && ./scripts/feeds update packages && ./scripts/feeds install -a"
	[[ -f "$OPENWRT_DIR/feeds/luci/luci.mk" ]] || \
		die "luci.mk missing; run: cd $OPENWRT_DIR && ./scripts/feeds update luci && ./scripts/feeds install -a"
}

link_one() {
	local src="$1" dest="$2" label="$3"
	[[ -d "$src" ]] || die "missing package source: $src"
	mkdir -p "$(dirname "$dest")"
	if [[ -e "$dest" || -L "$dest" ]]; then
		if [[ -L "$dest" ]]; then
			local cur
			cur="$(readlink -f "$dest" 2>/dev/null || readlink "$dest")"
			local want
			want="$(readlink -f "$src")"
			if [[ "$cur" == "$want" ]]; then
				echo "ok     $label already linked -> $dest"
				return 0
			fi
			echo "replace $label ($dest was -> $cur)"
			rm -f "$dest"
		else
			die "$dest exists and is not a symlink; move it aside first"
		fi
	fi
	ln -sfn "$src" "$dest"
	echo "linked $label -> $dest"
}

cmd_link() {
	resolve_openwrt "${1:-}"
	link_one "$PKG_KOIDDNS_SRC" "$OPENWRT_DIR/package/koiddns" "koiddns"
	link_one "$PKG_LUCI_SRC" "$OPENWRT_DIR/package/luci-app-koiddns" "luci-app-koiddns"
	# Force package index rescan on next make
	rm -f "$OPENWRT_DIR/tmp/.packageinfo" "$OPENWRT_DIR/tmp/.packagedeps" 2>/dev/null || true
	echo
	echo "Next:"
	echo "  $0 enable"
	echo "  $0 compile all"
	echo "  # or: cd $OPENWRT_DIR && make menuconfig  # Network -> koiddns, LuCI -> luci-app-koiddns"
}

cmd_unlink() {
	resolve_openwrt "${1:-}"
	for name in koiddns luci-app-koiddns; do
		local dest="$OPENWRT_DIR/package/$name"
		if [[ -L "$dest" ]]; then
			rm -f "$dest"
			echo "removed $dest"
		elif [[ -e "$dest" ]]; then
			echo "skip    $dest (not a symlink)"
		else
			echo "absent  $dest"
		fi
	done
}

cmd_status() {
	resolve_openwrt "${1:-}"
	echo "OPENWRT_DIR=$OPENWRT_DIR"
	echo "REPO_ROOT=$ROOT"
	echo
	for name in koiddns luci-app-koiddns; do
		local dest="$OPENWRT_DIR/package/$name"
		if [[ -L "$dest" ]]; then
			echo "$name: LINK -> $(readlink "$dest")"
		elif [[ -d "$dest" ]]; then
			echo "$name: DIR  $dest"
		else
			echo "$name: MISSING"
		fi
	done
	echo
	if [[ -f "$OPENWRT_DIR/.config" ]]; then
		grep -E '^CONFIG_PACKAGE_(koiddns|luci-app-koiddns)=' "$OPENWRT_DIR/.config" 2>/dev/null || \
			echo "CONFIG: packages not enabled in .config yet"
	else
		echo "CONFIG: no .config (run make menuconfig / defconfig first)"
	fi
}

cmd_enable() {
	resolve_openwrt "${1:-}"
	[[ -f "$OPENWRT_DIR/.config" ]] || die "no .config; create one first (make defconfig / menuconfig)"
	[[ -x "$OPENWRT_DIR/scripts/config/conf" ]] || {
		make -C "$OPENWRT_DIR/scripts/config" conf >/dev/null
	}

	# Ensure packages are visible after link
	rm -f "$OPENWRT_DIR/tmp/.packageinfo" "$OPENWRT_DIR/tmp/.packagedeps" 2>/dev/null || true

	(
		cd "$OPENWRT_DIR"
		# Refresh package metadata so symbols exist
		make prepare-tmpinfo >/dev/null 2>&1 || make package/index >/dev/null 2>&1 || true

		./scripts/config/conf --set-val CONFIG_PACKAGE_koiddns=y Config.in 2>/dev/null || \
			sed -i -e '/^CONFIG_PACKAGE_koiddns[=]/d' \
			       -e '/^# CONFIG_PACKAGE_koiddns is not set$/d' .config
		grep -q '^CONFIG_PACKAGE_koiddns=y' .config 2>/dev/null || echo 'CONFIG_PACKAGE_koiddns=y' >>.config

		./scripts/config/conf --set-val CONFIG_PACKAGE_luci-app-koiddns=y Config.in 2>/dev/null || true
		sed -i -e '/^# CONFIG_PACKAGE_luci-app-koiddns is not set$/d' .config
		grep -q '^CONFIG_PACKAGE_luci-app-koiddns=y' .config 2>/dev/null || echo 'CONFIG_PACKAGE_luci-app-koiddns=y' >>.config

		# golang host needed to cross-build koiddns
		grep -q '^CONFIG_PACKAGE_golang' .config 2>/dev/null || true

		make defconfig >/dev/null
	)

	echo "enabled in .config:"
	grep -E '^CONFIG_PACKAGE_(koiddns|luci-app-koiddns)=' "$OPENWRT_DIR/.config" || true
}

cmd_compile() {
	local target="${1:-all}"
	shift || true
	# allow: compile all /mdata/openwrt
	if [[ "${1:-}" == /* || "${1:-}" == .* ]]; then
		resolve_openwrt "$1"
	else
		resolve_openwrt ""
	fi

	[[ -L "$OPENWRT_DIR/package/koiddns" || -d "$OPENWRT_DIR/package/koiddns" ]] || \
		die "koiddns not linked; run: $0 link"
	[[ -f "$OPENWRT_DIR/.config" ]] || die "no .config"

	local pkgs=()
	case "$target" in
		koiddns|bin|binary) pkgs=(package/koiddns/compile) ;;
		luci|luci-app|luci-app-koiddns) pkgs=(package/luci-app-koiddns/compile) ;;
		all|"") pkgs=(package/koiddns/compile package/luci-app-koiddns/compile) ;;
		*) die "unknown compile target: $target (use koiddns|luci|all)" ;;
	esac

	echo "cd $OPENWRT_DIR && make -j$JOBS ${pkgs[*]} V=s"
	(
		cd "$OPENWRT_DIR"
		make -j"$JOBS" "${pkgs[@]}" V=s
	)

	echo
	echo "IPK search:"
	find "$OPENWRT_DIR/bin" -name 'koiddns*.ipk' -o -name 'luci-app-koiddns*.ipk' 2>/dev/null | head -20 || true
}

main() {
	local cmd="${1:-}"
	shift || true
	case "$cmd" in
		link)    cmd_link "$@" ;;
		unlink)  cmd_unlink "$@" ;;
		status)  cmd_status "$@" ;;
		enable)  cmd_enable "$@" ;;
		compile) cmd_compile "$@" ;;
		-h|--help|help|"") usage 0 ;;
		*) usage 1 ;;
	esac
}

main "$@"
