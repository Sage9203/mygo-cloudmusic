# 依赖与补丁

Go 模块版本由 go.mod 和 go.sum 固定，完整对应源码在 vendor/。许可证汇总见 THIRD-PARTY-LICENSES.txt，补充告知在 third_party/NOTICE.md。

MyGo 固定为 v0.10.0，包含音频输出、窗口帧调度和测试工具的局部修改，并回移 [Windows DirectWrite 字重 #2142](https://github.com/egoist/mygo/pull/2142)、[更新残留清理 #2465](https://github.com/egoist/mygo/pull/2465)、[第二实例通知 #2437](https://github.com/egoist/mygo/pull/2437) 和 [输入法撤销 #2385](https://github.com/egoist/mygo/pull/2385)。补丁在 `patches/mygo-v0.10.0-local.patch`，当前 vendor 已应用。

在上述补丁之后应用 `patches/mygo-v0.10.0-followups.patch`，包含 [冷启动时的第二实例通知 #2544](https://github.com/egoist/mygo/pull/2544) 和 [退出动画图层释放 #2581](https://github.com/egoist/mygo/pull/2581)。

重新生成 vendor 会覆盖这些修改。升级依赖时须核对补丁、更新来源哈希并运行音频、界面和应用测试；不能只修改 go.mod。

模块许可清单见 dependency-inventory.json，补充许可见 additional-notice-inventory.json，嵌入文件与源码告知分别见 embed-inventory.json、source-header-notices.json。vendor-source-hashes.json 记录当前第三方源码哈希。

扫描告警涉及的测试数据、NSIS 告知与实际分发范围见 [扫描审查说明](LICENSE_REVIEW.md)。
