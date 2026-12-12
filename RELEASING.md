# 构建与发布

## Windows x64

需要 Git、PowerShell 和 Go 1.27.5。完整依赖已包含在 `vendor/` 中。

在仓库根目录运行：

```powershell
powershell -NoProfile -File scripts/build-windows.ps1
```

脚本会运行测试、静态检查和 Windows 构建，输出位于 `build/windows-amd64/`。首次打包可能需要下载安装器工具；`-Offline` 仅用于已准备好相关缓存的环境。

只需要便携 EXE 时，可用下面的命令跳过 NSIS 安装器构建。

```powershell
powershell -NoProfile -File scripts/build-windows.ps1 -Offline -SkipInstaller
```

这条命令也会运行完整检查。如果当前工作区不能创建构建暂存目录，可以在可写的本机临时目录中解压对应源码，再运行同一条命令。

## 检查

账号交互测试使用模拟网络和临时目录，不需要真实账号。带 `LIVE` 的联网测试须由开发者主动启用。更多说明见 [测试](docs/TESTING.md)。

## 发布

先执行[许可发布复核清单](docs/LICENSE_REVIEW.md)，逐项检查匹配文件、构建输入和两个发布包。确认对应提交的 GitHub Actions 通过后，从该提交创建版本标签，并提供便携包、完整对应源码和 SHA256 校验文件。预发布版本应在 Release 中勾选 Pre-release。

保留 LICENSE、第三方许可和必要的构建文件。发布包不要包含凭据、缓存、日志、个人截图或应用数据。尚未验证的设备、平台或安装流程应如实说明。

当前工作流负责检查和构建，不自动发布 Release。依赖版本及补丁说明见 [DEPENDENCIES.md](docs/DEPENDENCIES.md)。
