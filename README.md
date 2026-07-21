# Banner Fingerprint Recognition System

基于 Golang 的 Banner 指纹识别系统。接收网络扫描原始数据（ip、port、banner），识别对应的协议、软件与版本信息。

## 架构

```
Client (CLI)  ── HTTP POST /fingerprint ──>  Server (API)
                    <── JSON results ───
```

- **Server**: HTTP API 服务，内置规则匹配引擎
- **Client**: 独立 CLI 程序，读取本地 JSON 文件，调用 Server 识别

## 快速启动

```bash
# 一键启动（server + client 自动执行）
docker compose up --build

# 仅启动 server（client 需手动运行）
docker compose up --build server

# 手动运行 client
docker compose --profile manual run --rm client
```

## API 接口

### POST /fingerprint — 批量识别

```bash
curl -X POST http://localhost:8080/fingerprint \
  -H "Content-Type: application/json" \
  -d '[{"ip":"1.2.3.4","port":22,"banner":"SSH-2.0-OpenSSH_8.9p1 Ubuntu-3"}]'
```

响应：
```json
[{"ip":"1.2.3.4","port":22,"protocol":"SSH","product":"OpenSSH","version":"8.9p1","os_hint":"Ubuntu","confidence":0.95}]
```

### GET /health — 健康检查

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## 客户端使用

```bash
# 本地直接运行（需要先启动 server）
go run ./cmd/client -input example_data/input.json -server http://localhost:8080

# Docker 方式（server 已启动）
docker compose --profile manual run --rm client
```

## 识别能力

| 协议 | 产品 | 识别依据 |
|------|------|----------|
| SSH | OpenSSH | Banner 正则匹配 |
| HTTP | nginx, Apache, Jetty, IIS | Server 响应头解析 |
| MySQL | MySQL | 二进制协议头版本提取 |
| Redis | Redis | 错误/响应特征判断 |
| FTP | ProFTPD, vsFTPd, Pure-FTPd | 220 欢迎信息解析 |
| * | *unknown* | 无法识别时返回 `protocol: "unknown"` |

## 生产级特性

- **多阶段构建**: alpine 编译 → distroless 运行时，镜像总大小 ~15MB
- **非 root 运行**: distroless nonroot 用户 (65532)
- **健康检查**: Docker HEALTHCHECK + compose depends_on 条件等待
- **网络收敛**: server 不暴露端口到宿主机，仅内网通信
- **规则解耦**: 指纹规则以 JSON 文件独立管理，新增协议无需改代码
- **优雅关闭**: 监听 SIGTERM/SIGINT，超时后强制退出
- **只读文件系统**: 容器 rootfs 只读挂载
- **权限收紧**: drop ALL capabilities，禁止提权

## 项目结构

```
├── cmd/server/              # Server 入口
├── cmd/client/              # Client 入口
├── internal/
│   ├── api/                 # HTTP 服务层
│   ├── matcher/             # 指纹匹配引擎
│   └── model/               # 数据模型
├── rules/
│   └── fingerprints.json   # 指纹规则（可扩展）
├── example_data/            # 示例数据
├── Dockerfile.*             # 多阶段构建
├── docker-compose.yml       # 服务编排
└── README.md
```

## 扩展规则

编辑 `rules/fingerprints.json` 添加新的匹配规则：

```json
{
  "protocol": "HTTP",
  "product": "nginx",
  "version_extract": "nginx/([\\d.]+)",
  "pattern": "Server: nginx/",
  "confidence": 0.9,
  "priority": 10
}
```
