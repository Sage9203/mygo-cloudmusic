# 依赖与补丁

Go 模块版本由 go.mod 和 go.sum 固定，完整对应源码在 vendor/。许可证汇总见 THIRD-PARTY-LICENSES.txt，补充告知在 third_party/NOTICE.md。

MyGo 固定为 v0.11.1。正式版已包含先前本地回移的 Windows 字重、启动清理、单实例通知、输入法撤销及退出图层修复。音频输出、即时绘制动画时钟、测试点击目标和补充回归测试依然保存在 `patches/mygo-v0.11.1-local.patch`。CloudMusic 的 MP3 错误处理保留在应用播放器。

preview.19 在相同补丁中回移 [MyGo #4166](https://github.com/egoist/mygo/pull/4166)（MyGo contributors，MIT），仅修改 Windows 保存位置的恢复逻辑，沿用 v0.11.1 的 `platform.FitWindow`。本地布局回归测试位于 `internal/windows/restore_work_test.go`。

重新生成 vendor 会覆盖这些修改。用 `go mod vendor` 后应用该补丁，再核对来源哈希并运行音频、界面和应用测试。

模块许可清单见 dependency-inventory.json，补充许可见 additional-notice-inventory.json，嵌入文件与源码告知分别见 embed-inventory.json、source-header-notices.json。vendor-source-hashes.json 记录当前第三方源码哈希。

扫描告警涉及的测试数据、NSIS 告知与实际分发范围见 [扫描审查说明](LICENSE_REVIEW.md)。
