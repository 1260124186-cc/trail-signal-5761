# trail-signal-5761 Docker 交付说明

## 项目概览
- Trail Signal 帮助公园巡护员和区域主管在本地 HTTP 服务中记录、分级、分派并关闭步道设施观察。数据写入 JSON 文件，适合没有稳定网络的巡护站点。
- Go module: `example.com/trailsignal`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/trailsignal
```
```bash
go run ./cmd/trailsignal-server
```

## Docker 构建

```bash
./build_benzhi_docker.sh trail-signal-5761-benzhi linux/amd64
docker run --rm -it trail-signal-5761-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18080`
