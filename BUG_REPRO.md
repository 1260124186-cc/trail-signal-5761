# 修复前故障复现（Docker）

## 项目与标准命令

项目为 trail-signal。已在当前机器平台使用 Go 官方多架构基础镜像构建镜像 `go-trail-signal__002-bug:20260822`；镜像构建以及容器内 `go build ./...` 均成功。容器中的故障触发命令如下：

```sh
$ go test -count=1 -run TestRegression002ValidCloseSummary ./internal/httpapi
```

## 环境构建与编译

Docker 镜像构建成功，容器内 Go 工具链信息和 `go build ./...` 均返回成功。随后在同一镜像中执行下面的定向业务复现命令。

## 故障触发步骤

1. 使用已构建的 `go-trail-signal__002-bug:20260822` 启动一次性容器。
2. 在容器工作目录执行上述定向命令。
3. 命令返回非零状态，输出如下。

## 实际错误输出

```text
$ go test -count=1 -run TestRegression002ValidCloseSummary ./internal/httpapi
--- FAIL: TestRegression002ValidCloseSummary (0.00s)
    regression_002_test.go:67: close response lost resolution: {"id":"obs-0001","title":"Gate","location":"Central","details":"Gate needs inspection","severity":2,"priority":36,"status":"closed","team":"visitor-center","resolution":"","created_at":"2026-08-22T08:42:26.555035759Z","updated_at":"2026-08-22T08:42:26.555469301Z"}
FAIL
FAIL	example.com/trailsignal/internal/httpapi	0.003s
FAIL
```

## 期望行为

过短的处理说明应被拒绝；提供合法完成说明时，关闭请求应成功保留说明，进度摘要中的 closed 数量应为 1。
