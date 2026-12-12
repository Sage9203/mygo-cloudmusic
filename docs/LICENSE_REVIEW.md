# 扫描结果与分发范围

扫描工具可能分析整个上游模块，而应用只使用其中部分包。处理告警时须核对命中文件、构建依赖和实际发布内容；不能只凭模块名称批准或拒绝。

## Windows amd64 发布复核清单

PR #13 的基线为 `c3666a4`，FOSSA 扫描 137317771。逐条展开 File matches 后，共 9 次匹配，涉及 3 个上游文件。路径相对于各自的模块根目录。

| FOSSA 告警 | 依赖 | 许可证及策略 | 全部匹配 |
| --- | --- | --- | --- |
| 24184281 | golang.org/x/text v0.44.0 | CC-BY-SA-3.0，Denied | A、B |
| 24184280 | golang.org/x/text v0.44.0 | CC-BY-SA-1.0，Denied | A、B |
| 24184279 | golang.org/x/text v0.44.0 | CC-BY-SA-2.0，Denied | A、B |
| 24184278 | golang.org/x/text v0.44.0 | CC-BY-SA-2.5，Denied | A、B |
| 24184277 | golang.org/x/crypto v0.60.0 | OpenSSL/SSLeay，Flagged | C |

- A 为 `internal/testtext/text.go`，包含来自 Creative Commons 许可页面的测试文本。项目没有收录或编译该测试数据包。
- B 为 `unicode/norm/normalize_test.go`，同样包含测试文本。正式构建不编译该测试文件。播放器使用的 `normalize.go` 是另一个文件。
- C 为 `chacha20/chacha_ppc64x.s`，构建条件为 `gc && !purego && (ppc64 || ppc64le)`，不适用于 amd64。

基线的 Windows CI 产物（运行 48938415658）和 EXE 源码路径记录均未发现这三个文件。Git 跟踪树及源码归档（含 `vendor`）中也没有对应路径或相同的 Git blob。五条人工处置仅限本项目及表中版本。同版本后续提交会继承处置，FOSSA 没有按路径限定范围。

每次发布依次复核以下项目。

1. 对照上表展开所有匹配，包括已忽略项。**匹配文件、依赖版本、vendor 内容或发布架构有变化时，先停止发布并重新审查，不得靠旧豁免放行。**
2. 对最终提交按实际构建参数检查编译文件、汇编和嵌入资源。当前目标为 Windows amd64、CGO_ENABLED=0，标签为 `mygo_nodownload,mygo_noinspector`。
3. 核对最终提交的 Windows 便携 ZIP 和完整源码 ZIP（含 vendor），检查 A、B、C 的路径与内容，确认未被改名收录。校验 EXE 内嵌提交和版本、源码归档提交及文件清单。发布后重新下载资产，复核上述项目和 SHA-256，再切换日用。

## AGPL-3.0-only

这是本项目自身声明的许可证，见根目录 LICENSE。扫描策略将其标为需要审查，不等于发现未声明的许可证。接受本项目的开源发布方式时，应仅针对本项目记录审核结论，并继续保留源码及对应分发义务。

## CPL-1.0 与 NSIS

`third_party/nsis/COPYING` 和 `THIRD-PARTY-LICENSES.txt` 保留了 NSIS 的完整许可告知，其中包括 LZMA 模块的 CPL-1.0 文本及链接例外。该告知不将本项目整体改为 CPL。

当前便携包不包含 NSIS 编译器或安装器；MyGo 的打包命令会使用 NSIS 生成单独的安装器。以后分发安装器时须单独核对组件、源码和许可要求。不要为消除扫描告警而删除必要告知。

## golang.org/x/net v0.64.0

v0.62.0 已避开 [GO-2026-6860](https://pkg.go.dev/vuln/GO-2026-6860) 与 [GO-2026-6866](https://pkg.go.dev/vuln/GO-2026-6866) 的受影响版本。两项公告涉及 `html` 包；播放器实际依赖的是 `publicsuffix`，vendor 中不包含 `html`。当前 v0.64.0 还纳入 [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) 与 [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052) 的模块修复。Windows 发布构建使用 Go 1.27.5，纳入对应标准库修复。

更新模块版本、校验和和清单后，应对新提交重新扫描。历史版本的报告仍可能显示原来的告警；审核结论应注明所针对的提交。

## MyGo 构建工具

MyGo v0.9.0 的构建命令引入了 RPM 打包依赖。将 circl 固定到 v1.6.3、compress 固定到 v1.20.2，以处理扫描提示。Windows x64 播放器的构建依赖图不包含这两个模块，完整源码包保留构建工具所需的源码和许可。
