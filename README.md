# Trail Signal

Trail Signal 帮助公园巡护员和区域主管在本地 HTTP 服务中记录、分级、分派并关闭步道设施观察。数据写入 JSON 文件，适合没有稳定网络的巡护站点。

## 目录
- `cmd/trailsignal-server`：HTTP 服务入口。
- `cmd/trailsignal`：离线运维入口。
- `internal/domain`：观察、状态、优先级、维护小组和事件模型。
- `internal/store`：JSON 文件持久化和数据快照。
- `internal/intake`、`internal/triage`、`internal/assignment`、`internal/lifecycle`：四类业务操作。
- `internal/httpapi`：健康检查和业务 API。
- `internal/report`：筛选、指标和摘要。

## 启动服务
```bash
TRAILSIGNAL_STORE=/tmp/trailsignal.json go run ./cmd/trailsignal-server
```

健康检查：`GET /healthz`。创建观察：`POST /observations`，JSON 字段为 `title`、`location`、`details`、`severity`。随后可调用 `POST /observations/{id}/triage`、`POST /observations/{id}/assign`（body 含 `team`）、`POST /observations/{id}/close`（body 含 `note`），以及 `GET /observations` 和 `GET /summary`。

## 开发
```bash
go build ./...
go test ./...
```

`TRAILSIGNAL_STORE` 默认是当前目录的 `trailsignal.json`。维护小组固定为 `ridge`、`valley` 和 `visitor-center`。
