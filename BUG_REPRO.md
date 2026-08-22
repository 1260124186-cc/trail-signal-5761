# 修复前故障复现（Docker）

## 项目与标准命令

- 当前平台：Docker Desktop（linux/arm64）。
- 构建命令：`docker buildx build --platform linux/arm64,linux/amd64 -f benzhi.Dockerfile -t go-trail-signal__017-bug:20260822 .`
- 容器内标准编译命令：`go build ./...`。

## 环境构建与编译

镜像构建成功，容器内 `go version` 输出为：

```text
go version go1.26.2 linux/arm64
```

容器内 `go build ./...` 成功，修复前环境可以完成编译。

## 故障触发步骤

在修复前环境中，让两个已经分级的观察同时请求分派到容量为 1 的同一维护小组，然后关闭其中一条观察，再为另一条观察请求分派，执行以下回归命令：

```text
go test -race -count=1 -run TestRegression017ConcurrentAssignmentsHonorCapacity ./internal/httpapi
go test -count=1 -run TestRegression017ClosedAssignmentReleasesCapacity ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestRegression017ConcurrentAssignmentsHonorCapacity (0.01s)
    regression_017_test.go:84: capacity was oversubscribed: success=2 rejected=0
FAIL
FAIL	example.com/trailsignal/internal/httpapi	0.778s
FAIL

--- FAIL: TestRegression017ClosedAssignmentReleasesCapacity (0.01s)
    regression_017_test.go:105: closed assignment incorrectly consumed capacity: 400
FAIL
FAIL	example.com/trailsignal/internal/httpapi	1.081s
FAIL
```

## 期望行为

容量为 1 的维护小组面对并发分派时只能接受一条请求，另一条应明确因容量不足失败；关闭已分派观察后，释放出的名额应能被后续观察重新使用。
