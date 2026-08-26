# 警务证据采集系统

一个用于治理警务证据全生命周期的 Go 服务：覆盖证据从**登记、采集、提交、审核、入库、封存、移交到处置**的完整状态流转，并通过**保管链记录**、**完整性校验**、**密级访问控制**与**保留策略**保证证据链真实、完整、可追溯。

项目仅使用 Go 标准库，可完全离线构建与测试。

## 功能概览

- 人员、案件、采集任务、证据的登记与查询；
- 证据采集工作流：登记 → 采集内容（计算 SHA-256）→ 提交审核 → 通过/驳回；
- 保管链记录：访问、封存/启封、移交、处置、完整性校验全部留痕；
- 密级访问控制：访问证据要求经办人密级不低于证据密级；
- 完整性扫描：定期重算内容哈希，发现不一致则把证据隔离为 `tampered`；
- 保留策略：按证据类型定义保留与处置规则，处置可要求审批；
- 后台完整性扫描调度与优雅停机。

## 环境要求

- Go 1.27 或更高版本（仅标准库，无第三方依赖）。

## 配置

环境变量（缺省值见 `.env.example`）：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `EVIDENCE_ADDR` | `127.0.0.1:8080` | HTTP 监听地址 |
| `EVIDENCE_SCAN_INTERVAL` | `60` | 完整性扫描周期（秒） |
| `EVIDENCE_LOG_LEVEL` | `info` | 日志级别 |

## 运行

```powershell
go run ./cmd/evidence
```

启动后可访问：

- `GET /healthz`、`GET /readyz` 健康/就绪探针；
- `GET /api/v1/officers` 等业务接口。

## 测试与静态检查

```powershell
go test ./... -count=1
go vet ./...
go build ./...
gofmt -l .
```

## API 契约

统一前缀 `/api/v1`，JSON 请求/响应。完整接口清单与请求体示例见 [docs/project-design.md](docs/project-design.md) 第 8 节。

## 架构

依赖方向：`api -> service -> domain/store/blobstore/hashutil`，`scheduler -> service`。稳定业务规则（`domain`）位于内层。

```text
cmd/evidence          入口、装配与优雅停机
internal/config       配置加载与校验
internal/clock        可注入时钟
internal/idgen        随机 ID 生成
internal/hashutil     SHA-256
internal/blobstore    证据内容对象存储（内存实现）
internal/domain       实体、密级、状态机与不变量
internal/service      用例编排
internal/store        持久化接口与内存实现
internal/api          HTTP 传输、DTO、校验、中间件
internal/scheduler    后台完整性扫描调度
```

详细设计（实体、不变量、状态机、工作流、失败行为）见 [docs/project-design.md](docs/project-design.md)。
