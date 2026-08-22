# 修复前故障复现（Docker）

## 项目与标准命令

- 项目：Trail Signal
- 平台：Docker Desktop（linux/arm64）
- 镜像构建：`docker build -f benzhi.Dockerfile .`
- 容器内编译：`go build ./...`
- 故障触发：`go test -count=1 -run TestRegression007 ./internal/httpapi`

## 环境构建与编译

Docker 镜像构建和容器内 `go build ./...` 均成功；基础镜像为 `golang:1.26.2`，本机验证平台为 `linux/arm64`。

## 故障触发步骤

在修复前代码上，将回归测试临时放入 `internal/httpapi/`，执行：

```text
go test -count=1 -run TestRegression007 ./internal/httpapi
```

测试覆盖缺少查询参数、错误 HTTP 方法、不完整观察操作路径和未知动作名等公开请求。

## 实际错误输出

```text
$ go test -count=1 -run TestRegression007 ./internal/httpapi
--- FAIL: TestRegression007MalformedBoundaries (0.00s)
    regression_007_test.go:25: panic for POST /observations/obs-0001: runtime error: index out of range [2] with length 2
--- FAIL: TestRegression007UnknownAction (0.00s)
    regression_007_test.go:54: unknown action 200 {"id":"obs-0001","title":"Marker","location":"North","details":"A valid observation detail","severity":3,"priority":54,"status":"triaged","team":"","resolution":"","created_at":"2026-08-22T09:11:20.672634Z","updated_at":"2026-08-22T09:11:20.672894Z"}
FAIL
FAIL\texample.com/trailsignal/internal/httpapi\t1.813s
FAIL
```

## 期望行为

所有 malformed 请求都应在 HTTP 边界稳定返回安全状态码，不应 panic，也不应进入后续观察业务流程；不支持的方法应返回 `405`，不完整或未知动作路径应返回 `404`。
