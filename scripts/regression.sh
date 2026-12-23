#!/usr/bin/env bash
# Local regression smoke for koiddns (no cloud API calls).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

BIN="$(mktemp)"
TMPDIR="$(mktemp -d)"
trap 'rm -f "$BIN"; rm -rf "$TMPDIR"' EXIT

pass=0
fail=0
check() {
	local name="$1"
	shift
	if "$@"; then
		echo "PASS  $name"
		pass=$((pass + 1))
	else
		echo "FAIL  $name"
		fail=$((fail + 1))
	fi
}

echo "== unit tests =="
go test ./... -count=1
check "go test ./..." true

echo "== race =="
go test ./dns ./config ./util -race -count=1
check "go test -race" true

echo "== build =="
go build -o "$BIN" ./cmd
check "go build ./cmd" test -x "$BIN"

echo "== CLI =="
"$BIN" --help >/dev/null
check "cli --help" true

SAMPLE="$TMPDIR/sample.yaml"
"$BIN" --generate-config "$SAMPLE"
"$BIN" --config "$SAMPLE" --validate
check "yaml sample validates" true

UCI="$TMPDIR/koiddns"
cp luci-app-koiddns/root/etc/config/koiddns "$UCI"
"$BIN" --config "$UCI" --validate
check "shipped UCI validates" true

"$BIN" --help 2>&1 | grep -q '/etc/config/koiddns'
check "help mentions UCI path" true

echo "== luci CRUD structure =="
check "overview.js" test -f luci-app-koiddns/htdocs/luci-static/resources/view/koiddns/overview.js
check "providers.js" test -f luci-app-koiddns/htdocs/luci-static/resources/view/koiddns/providers.js
check "domains.js" test -f luci-app-koiddns/htdocs/luci-static/resources/view/koiddns/domains.js
grep -q 'addremove = true' luci-app-koiddns/htdocs/luci-static/resources/view/koiddns/providers.js
check "providers addremove" true
grep -q 'addremove = true' luci-app-koiddns/htdocs/luci-static/resources/view/koiddns/domains.js
check "domains addremove" true
grep -q 'koiddns/providers' luci-app-koiddns/root/usr/share/luci/menu.d/luci-app-koiddns.json
check "menu providers" true
grep -q 'koiddns/domains' luci-app-koiddns/root/usr/share/luci/menu.d/luci-app-koiddns.json
check "menu domains" true
grep -q '^config provider' luci-app-koiddns/root/etc/config/koiddns
check "default UCI has provider" true
grep -q '^config domain' luci-app-koiddns/root/etc/config/koiddns
check "default UCI has domain" true
test ! -f luci-app-koiddns/root/etc/koiddns.yaml
check "no legacy yaml default" true

echo "== openwrt dumps =="
if [[ -d /mdata/openwrt/feeds/luci ]]; then
	make -C openwrt/koiddns DUMP=1 TOPDIR=/mdata/openwrt >/dev/null
	check "koiddns DUMP" true
	make -C luci-app-koiddns DUMP=1 TOPDIR=/mdata/openwrt >/dev/null
	check "luci-app DUMP" true
else
	echo "SKIP  openwrt dumps"
fi

echo
echo "Regression summary: $pass passed, $fail failed"
[[ "$fail" -eq 0 ]]
