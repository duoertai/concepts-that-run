# Go Setup / Go 环境配置

## English

Install the latest stable Go release for your operating system and CPU
architecture. If an example specifies a Go version, use that version instead.
[Go downloads](https://go.dev/dl/) · [Installation guide](https://go.dev/doc/install)

Open a new terminal and verify that Go is available.

```sh
go version
go env GOOS GOARCH
```

The first command prints the Go version. The second prints the operating system
and architecture Go is configured to build for. Include both outputs when
sharing experiment results. If your terminal cannot find `go`, check your
`PATH` against the installation guide.

## 简体中文

安装与你的操作系统和 CPU 架构匹配的最新稳定版 Go。如果示例指定了 Go 版本，请使用该版本。
[Go 下载](https://go.dev/dl/) · [安装指南](https://go.dev/doc/install)

打开一个新的终端，确认 Go 命令可用。

```sh
go version
go env GOOS GOARCH
```

第一条命令输出 Go 版本，第二条命令输出 Go 当前配置的目标操作系统和架构。分享实验结果时，请附上这两条命令的输出。如果终端找不到 `go`，请按照安装指南检查 `PATH`。
