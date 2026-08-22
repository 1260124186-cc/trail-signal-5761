# 修复前故障复现（Docker）

## 项目与标准命令

- 当前平台：Docker Desktop（linux/arm64）。
- 构建命令：`docker buildx build --platform linux/arm64,linux/amd64 -f benzhi.Dockerfile -t go-trail-signal__016-bug:20260822 .`
- 容器内标准编译命令：`go build ./...`。

## 环境构建与编译

镜像构建成功，容器内 `go version` 输出为：

```text
go version go1.26.2 linux/arm64
```

容器内 `go build ./...` 成功，修复前环境可以完成编译。

## 故障触发步骤

在修复前环境中，先提交一条格式错误的创建请求或一条字段非法的创建请求，再提交合法创建请求，分别执行以下回归命令：

```text
go test -count=1 -run TestRegression016MalformedCreateDoesNotBlockNextCreate ./internal/httpapi
go test -count=1 -run TestRegression016InvalidCreateDoesNotBlockNextCreate ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestRegression016MalformedCreateDoesNotBlockNextCreate (0.00s)
    regression_016_test.go:30: malformed request blocked valid create: 503 {"error":"observation creation already running"}
FAIL
FAIL	example.com/trailsignal/internal/httpapi	0.717s
FAIL

--- FAIL: TestRegression016InvalidCreateDoesNotBlockNextCreate (0.00s)
    regression_016_test.go:44: invalid request blocked valid create: 503 {"error":"observation creation already running"}
FAIL
FAIL	example.com/trailsignal/internal/httpapi	0.496s
FAIL
```

## 期望行为

格式错误或字段非法的创建请求应结束本次处理并返回对应的客户端错误；随后到达的合法创建请求不应继续被错误地判定为“创建已在进行”，而应正常创建观察并返回成功响应。
