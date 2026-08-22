# 修复前故障复现（Docker）

## 项目与标准命令

- 项目：Trail Signal
- 平台：Docker Desktop（linux/arm64）
- 镜像：`go-trail-signal__013-bug:20260822`
- 容器内工具链：Go 1.26.2
- 容器内编译：`go build ./...`
- 故障触发：`go test -count=1 -run TestRegression013CancelledExportReleasesNextExport ./internal/httpapi`

## 环境构建与编译

已于 2026-08-22 在当前机器使用 `benzhi.Dockerfile` 构建修复前镜像；构建、容器内 `go version`、`go build ./...` 以及不含私有测试的 `go test ./...` 均成功。私有回归测试只在一次性验证工作区中临时放入相应包目录执行，不会包含在模型可见的 `env/` 中。

## 故障触发步骤

1. 使用上述修复前镜像启动一次性容器。
2. 将对应私有回归测试临时材料化到容器工作目录的目标包。
3. 在 `/app` 执行标准命令：

```sh
$ go test -count=1 -run TestRegression013CancelledExportReleasesNextExport ./internal/httpapi
```

4. 命令返回非零状态，复现 HTTP 入口上的修复前故障。

## 实际错误输出

```text
$ go test -count=1 -run TestRegression013CancelledExportReleasesNextExport ./internal/httpapi
--- FAIL: TestRegression013CancelledExportReleasesNextExport (0.00s)
    regression_013_test.go:21: a cancelled export blocked later exports: 503 {"error":"observation export already running"}
FAIL
FAIL	example.com/trailsignal/internal/httpapi	...
FAIL
```

## 期望行为

请求取消时必须释放导出门禁；后续 GET /observations/export 应正常完成，而不是收到 503。
