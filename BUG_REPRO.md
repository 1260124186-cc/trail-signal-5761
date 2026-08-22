# 修复前故障复现（Docker）

## 项目与标准命令

- 项目：Trail Signal
- 平台：Docker Desktop（linux/arm64）
- 镜像构建：`docker build -f benzhi.Dockerfile .`
- 容器内编译：`go build ./...`
- 故障触发：`go test -race -count=1 -run TestRegression008ConcurrentDashboardRefresh ./internal/httpapi`

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均成功；基础镜像为 `golang:1.26.2`，本机验证平台为 `linux/arm64`。

## 故障触发步骤

在修复前代码上，将并发回归测试临时放入 `internal/httpapi/`，同时交替刷新观察列表和进度摘要：

```text
go test -race -count=1 -run TestRegression008ConcurrentDashboardRefresh ./internal/httpapi
```

测试使用 24 个 goroutine 交替请求 `GET /observations` 与 `GET /summary`，每个 goroutine 重复刷新 25 次。

## 实际错误输出

```text
==================
WARNING: DATA RACE
Read at ... by goroutine ...:
  runtime.mapaccess1_faststr()
  example.com/trailsignal/internal/httpapi.cachedSummary()
  example.com/trailsignal/internal/httpapi.(*Server).summary()
Previous write at ... by goroutine ...:
  example.com/trailsignal/internal/httpapi.rememberSummary()
  example.com/trailsignal/internal/httpapi.(*Server).summary()
==================
fatal error: concurrent map read and map write
FAIL	example.com/trailsignal/internal/httpapi	...
```

同一命令连续 5 次执行均为红色，并报告数据竞争或并发 map 读写错误。

## 期望行为

并发刷新观察列表和进度摘要时不应出现 race detector 报告、并发 map 崩溃或请求中断；新观察提交后，后续刷新应能安全读取一致的最新结果。
