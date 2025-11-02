// init.go 初始化插件包
// 通过空白导入（_）的方式注册所有插件，触发各插件的 init() 函数进行注册
package main

import (
	// 导入 MaxMind 格式插件（GeoLite2, DB-IP, IPInfo）
	_ "github.com/Loyalsoldier/geoip/plugin/maxmind"
	// 导入 Mihomo 格式插件（MRS）
	_ "github.com/Loyalsoldier/geoip/plugin/mihomo"
	// 导入纯文本格式插件（文本、Clash、Surge）
	_ "github.com/Loyalsoldier/geoip/plugin/plaintext"
	// 导入 SingBox 格式插件（SRS）
	_ "github.com/Loyalsoldier/geoip/plugin/singbox"
	// 导入特殊功能插件（查找、合并、测试等）
	_ "github.com/Loyalsoldier/geoip/plugin/special"
	// 导入 V2Ray 格式插件（GeoIP.dat）
	_ "github.com/Loyalsoldier/geoip/plugin/v2ray"
)
