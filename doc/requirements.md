# Banner 指纹识别系统 — MVP 需求文档

## 1. 项目概述

开发一个基于 Golang 的 Banner 指纹识别系统，接收网络扫描原始数据（ip、port、banner），识别对应的协议、软件与版本信息，以 Client + Server 架构、Docker Compose 一键启动方式交付。

## 2. 架构设计

```
┌──────────┐     HTTP POST /fingerprint     ┌──────────┐
│  Client  │ ──────────────────────────────> │  Server  │
│ (CLI)    │                                 │ (API)    │
│          │ <── JSON 识别结果 ───────────── │          │
└──────────┘                                 └──────────┘
```

- **Server**: HTTP API 服务，提供指纹识别引擎
- **Client**: 独立 CLI 程序，读取本地 JSON 文件，调用 Server 进行识别

## 3. API 设计

### POST /fingerprint — 批量识别

请求体：
```json
[
  {"ip": "1.2.3.4", "port": 22, "banner": "SSH-2.0-OpenSSH_8.9p1 Ubuntu-3"},
  {"ip": "1.2.3.5", "port": 80, "banner": "HTTP/1.1 200 OK\r\nServer: nginx/1.24.0\r\n..."}
]
```

响应体：
```json
[
  {"ip": "1.2.3.4", "port": 22, "protocol": "SSH", "product": "OpenSSH", "version": "8.9p1", "os_hint": "Ubuntu", "confidence": 0.95},
  {"ip": "1.2.3.5", "port": 80, "protocol": "HTTP", "product": "nginx", "version": "1.24.0", "os_hint": "", "confidence": 0.9}
]
```

### GET /health — 健康检查

响应：
```json
{"status": "ok"}
```

## 4. 识别字段

| 字段 | 类型 | 说明 |
|------|------|------|
| ip | string | 目标 IP |
| port | int | 目标端口 |
| protocol | string | 协议名，识别不出为 "unknown" |
| product | string | 软件产品名 |
| version | string | 版本号 |
| os_hint | string | 操作系统提示（可选） |
| confidence | float | 置信度 0~1 |

## 5. 支持的协议

| 协议 | 产品 | 识别方式 |
|------|------|----------|
| SSH | OpenSSH | Banner 正则提取 |
| HTTP | nginx / Apache / Jetty / IIS | Server 头解析 |
| MySQL | MySQL | 二进制协议头解析 |
| Redis | Redis | 错误/响应特征识别 |
| FTP | ProFTPD / vsFTPd / Pure-FTPd | 220 欢迎信息解析 |

## 6. 生产级部署要求

- Docker Compose 一键启动
- 多阶段构建（最小镜像）
- 非 root 用户运行
- 健康检查机制
- 容器间网络收敛
- 优雅关闭
- 只读文件系统

## 7. 目录结构

```
interview/
├── doc/                      # 文档
├── cmd/server/               # Server 入口
├── cmd/client/               # Client 入口
├── internal/                 # 内部包
│   ├── api/                  # HTTP 服务层
│   ├── matcher/              # 指纹匹配引擎
│   └── model/                # 数据模型
├── rules/                    # 指纹规则（JSON）
├── example_data/             # 示例数据
├── server.Dockerfile         # Server 镜像构建
├── client.Dockerfile         # Client 镜像构建
├── docker-compose.yml        # 服务编排
└── README.md                 # 项目说明
```
