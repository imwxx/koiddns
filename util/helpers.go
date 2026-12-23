package util

import "fmt"

func ShowHelp() {
	fmt.Print(`koiddns 使用说明：
--help                  显示帮助信息
--generate-config FILE  生成示例 YAML 配置文件
--validate              校验配置文件格式后退出（与 --config 配合）
--config FILE           配置文件路径（默认 /etc/config/koiddns，支持 UCI 或 YAML）
--daemon                以守护进程方式运行
--pidfile FILE          守护进程 PID 文件路径（默认 /var/run/koiddns.pid）
--logfile FILE          守护进程日志文件路径（默认 /var/log/koiddns.log）

OpenWrt / LuCI 使用 UCI（/etc/config/koiddns）：
  config main / config provider / config domain
也可用 YAML（见 --generate-config）。

UCI 示例：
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
`)
}
