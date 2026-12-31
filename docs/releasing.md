# ServeGo 发行手册

代码版本由 Git 标签确定，格式为 `v主版本.次版本.补丁版本`，候选版本追加 `-rc.序号`。例如 `v0.1.0-rc.3`。直接从开发目录运行时显示 `dev`。

## 收到发行包后

按运行环境选择文件。`amd64` 适用于 Intel 和 AMD 的 64 位处理器，`arm64` 适用于 64 位 ARM 处理器。

| 平台 | 文件名中的平台标记 |
| --- | --- |
| Windows x64 | `windows_amd64.zip` |
| Linux x64、ARM64 | `linux_amd64.tar.gz`、`linux_arm64.tar.gz` |
| macOS Intel、Apple 芯片 | `darwin_amd64.tar.gz`、`darwin_arm64.tar.gz` |
| 需要自行编译或使用 Docker Compose | `source.zip` |

先核对可信渠道提供的 `SHA256SUMS`，再解压需要的文件。以下例子检查一个候选包。只有下载了清单中全部文件时，才适合直接运行 `sha256sum --check SHA256SUMS`。

```sh
# Linux
sha256sum servego_0.1.0-rc.3_linux_amd64.tar.gz
# macOS
shasum -a 256 servego_0.1.0-rc.3_darwin_arm64.tar.gz
```

```powershell
Get-FileHash -Algorithm SHA256 .\servego_0.1.0-rc.3_windows_amd64.zip
```

将输出与清单中同名文件的摘要逐字对照。校验和可帮助发现损坏，不能独立证明发布者身份。当前流水线没有配置可执行文件签名或 macOS 公证。遇到系统安全提示时，应先确认来源或自行从审阅过的源码编译。

在解压目录运行 `./servego version` 和 `./servego demo`。PowerShell 使用 `.\servego.exe`。试用步骤见[快速开始](../README.md)。升级既有实例前，请按[维护手册](deployment.md)准备备份和对应密钥，确认服务工作目录与数据路径。

## 维护者本地打包

使用独立且干净的 Git 工作目录，安装 `go.mod` 指定的 Go、Node.js 22.12+、npm 和 [GoReleaser](https://goreleaser.com/install/) 2.20.7。以下命令在仓库根目录运行。Go 在编译时嵌入前端，务必先构建前端。

```sh
npm ci --prefix web
npm run build --prefix web
go mod download
node scripts/notices.mjs
git diff --exit-code -- THIRD_PARTY_NOTICES.txt
goreleaser check
```

- 日常修改按[贡献指南](../CONTRIBUTING.md)验证涉及的模块。打包演练可使用 `goreleaser release --snapshot --skip=publish --parallelism=2`。请使用空的 `dist/` 输出目录，避免混入旧包。
- 生成正式候选包前，更新[变更记录](../CHANGELOG.md)和影响到的文档，确认 `git status --short` 为空。候选标签应指向已审阅的提交。用 `git describe --tags --exact-match` 检查标签。
- 在标签提交上运行一次 `npm test --prefix web` 和 `go test ./...`。验证通过后运行 `goreleaser release --skip=publish --parallelism=2`。输出位于 `dist/`。在 Linux x64 上运行 `bash scripts/check-release.sh`，逐包比对附带文档、样例和源文件清单，并试运行 Linux x64 程序。
- Docker 镜像独立构建。例如 `docker build --build-arg VERSION=v0.1.0-rc.3 -t servego:0.1.0-rc.3 .`。未带版本参数的本地构建显示 `dev`。

## 发布前复核

1. 确认有权按 [MIT](../LICENSE) 分发代码与素材，核对第三方声明。检查仓库历史、截图和源码包，排除个人资料、环境配置、凭据、数据库、备份和真实导出文件。
2. 检查 5 个平台包、1 个源码包和校验清单。平台包应包含使用说明、示例表格和许可文件。源码包应包含锁文件、SQL 迁移和容器配置。
3. 在可用的目标平台从解压目录运行 `version` 和 `demo`。再用全新的测试目录验证一次管理员初始化、导入、登记付款、加密备份与离线恢复。区分交叉编译结果与实际运行结果。
4. 公开仓库前配置[私密漏洞报告](../SECURITY.md)，核对项目简介、默认分支、贡献入口和发行说明。候选版本请明确标记为预发布。

仓库配置的 GitHub Actions 在 `v*` 标签推送时构建并上传工作流产物。工作流只请求仓库读取权限，不会创建 GitHub Release 或推送镜像。对外发布由维护者复核后单独执行。
