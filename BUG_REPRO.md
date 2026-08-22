# 修复前故障复现（Docker）

## 项目与标准命令

- 当前平台：Docker Desktop（linux/arm64）。
- 构建命令：`docker buildx build --platform linux/arm64,linux/amd64 -f benzhi.Dockerfile -t go-trail-signal__015-bug:20260822 .`
- 容器内标准编译命令：`go build ./...`。

## 环境构建与编译

镜像构建成功，容器内 `go version` 输出为：

```text
go version go1.26.2 linux/arm64
```

容器内 `go build ./...` 成功，修复前环境可以完成编译。

## 故障触发步骤

在修复前环境中，按顺序执行以下两个回归命令：

```text
go test -count=1 -run TestRegression015EventIdentitySurvivesReopen ./internal/app
go test -count=1 -run TestRegression015CloseHistoryPreservesEachTransition ./internal/lifecycle
```

## 实际错误输出

```text
--- FAIL: TestRegression015EventIdentitySurvivesReopen (0.00s)
    regression_015_test.go:26: event identifiers were reused after reopen: []domain.Event{domain.Event{ID:"evt-0001", ObservationID:"obs-0001", Kind:"created", From:"", To:"open", Actor:"system", Note:"observation created", At:time.Date(2026, time.August, 22, 14, 25, 44, 554441000, time.UTC)}, domain.Event{ID:"evt-0001", ObservationID:"obs-0002", Kind:"created", From:"", To:"open", Actor:"system", Note:"observation created", At:time.Date(2026, time.August, 22, 14, 25, 44, 555279000, time.UTC)}}
FAIL
FAIL	example.com/trailsignal/internal/app	0.757s
FAIL

--- FAIL: TestRegression015CloseHistoryPreservesEachTransition (0.00s)
    regression_015_test.go:31: close history lost transitions: []lifecycle.AuditEntry{lifecycle.AuditEntry{Time:"2026-08-22T14:25:46Z", Kind:"created", Note:"observation created"}}
FAIL
FAIL	example.com/trailsignal/internal/lifecycle	1.882s
FAIL
```

## 期望行为

重新打开同一个数据文件后，新事件编号应保持连续且唯一；完整的记录、分级、分派和关闭流程产生的每次状态转换都应按顺序保留在关闭历史中。
