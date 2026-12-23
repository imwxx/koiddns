# koiddns

Dynamic DNS client for **Aliyun** and **Tencent Cloud** (IPv4), with OpenWrt / LuCI support targeting **OpenWrt 25.12+**.

## Config

Default path: **`/etc/config/koiddns`**（UCI；也兼容 YAML 文件，用 `--config` 指定）。

### UCI（LuCI 增删查改）

```
config main 'main'
	option enabled '1'
	option execution_cycle_minutes '5'

config provider
	option name 'aliyun'
	option vendor 'aliyun'
	option access_key_id '...'
	option access_key_secret '...'

config domain
	option enabled '1'
	option sub_domain 'www'
	option primary_domain 'example.com'
	option provider 'aliyun'
	option record_type 'A'
	option line 'default'
	option value ''
	option record_id ''
	option priority '10'
```

### CLI

```
--help / --generate-config FILE / --validate / --config FILE
--daemon / --pidfile / --logfile
```

`--generate-config` 仍生成 YAML 样例；OpenWrt 上请用 LuCI 或 UCI。

## Run

```sh
/usr/bin/koiddns --config /etc/config/koiddns
```

## OpenWrt / luci-app-koiddns

菜单 **Services → KoidDNS**：

| 页 | 能力 |
|----|------|
| Overview | 状态、启用、周期、重启、校验 |
| Providers | 凭证 **增删查改**（GridSection） |
| Domains | 域名记录 **增删查改**（GridSection） |

```sh
./scripts/openwrt-link.sh link /mdata/openwrt   # 软链进 package/
./scripts/openwrt-link.sh enable                # .config 勾选 koiddns + luci-app-koiddns
./scripts/openwrt-link.sh compile all           # 交叉编译出 ipk
./scripts/openwrt-link.sh status                # 查看链接与 CONFIG
```

环境变量：`OPENWRT_DIR`（默认 `/mdata/openwrt`）、`JOBS`（默认 nproc）。

## Build / test

```sh
./build.sh
./scripts/regression.sh
```
