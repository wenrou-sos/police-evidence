# 警务证据采集系统 —— 项目设计文档

## 1. 问题、用户与非目标

### 1.1 要解决的问题

警务工作中，电子证据与物证需要在采集、提交、审核、入库、封存、移交、处置的全过程保持**真实、完整、可追溯**。传统纸质台账容易遗漏、篡改或断裂保管链，导致证据在司法环节失去证明力。

本系统提供一套**证据全生命周期管理**能力，把证据从采集到处置的每一个状态流转都纳入管理，并通过**保管链记录**、**完整性校验**、**密级访问控制**与**保留策略**，保证证据链完整、可审计、可验证。

### 1.2 目标用户

- **办案民警**：创建案件与采集任务，采集并提交证据，查看本人可访问的证据。
- **审核/监督人员**：审核证据来源与完整性，决定通过或驳回，执行封存/启封/处置。
- **管理人员**：定义保留策略、查看保管链与完整性校验结果、审计整体合规。

### 1.3 非目标（明确不做）

- 不做真实案件卷宗、人员组织架构、多机构协同或跨地域同步。
- 不做面向公众的报案、查询门户或消息推送。
- 不做证据的在线预览、音视频转码或内容语义分析。
- 不做 RBAC 权限菜单、计费、报表导出或报表看板。
- 基线版本以单进程 + 进程内存储为主，不做分布式一致性。

## 2. 业务实体与不变量

### 2.1 人员（Officer）

字段：ID、警号（全局唯一）、姓名、部门、密级（Clearance）。

### 2.2 案件（Case）

字段：ID、案件编号（全局唯一）、标题、案件类型、主办民警 ID、密级、状态（active/closed）、创建/更新时间。

### 2.3 证据（Evidence）

字段：

| 字段 | 含义 |
|---|---|
| ID | 内部唯一标识 |
| EvidenceNumber | 证据编号（全局唯一） |
| CaseID | 所属案件 |
| TaskID | 关联采集任务（可选） |
| Type | 证据类型（electronic/physical/document/audio_video） |
| Description | 描述 |
| Source | 来源 |
| Classification | 密级 |
| ContentHash | 证据内容 SHA-256 指纹 |
| StorageKey | 证据内容在对象存储中的键 |
| Status | 状态（见状态机） |
| HolderID | 当前保管人（民警 ID） |
| TransferToID | 移交目标（仅移交中非空） |
| CollectedBy | 采集人 |
| CollectedAt | 采集时间 |
| SealedAt | 封存时间 |
| CreatedAt / UpdatedAt | 创建/更新时间 |

### 2.4 采集任务（CollectionTask）

字段：ID、任务编号（全局唯一）、CaseID、采集对象、负责人 ID、截止时间、状态、创建/更新时间。

### 2.5 保管链记录（CustodyRecord）

字段：ID、EvidenceID、动作、来源保管人、目标保管人、经办人、内容哈希、备注、时间戳。

### 2.6 保留策略（RetentionPolicy）

字段：ID、证据类型、最短保留天数、最长保留天数、处置是否需审批、状态（enabled/disabled）。

### 2.7 核心不变量

1. 证据编号、案件编号、任务编号、警号均全局唯一。
2. 证据内容哈希在采集时计算，之后不可由业务接口直接改写。
3. 只有 `pending` 证据能 `submitted`，只有 `submitted/reviewing` 能进入审核判定，审核通过才到 `active`。
4. 封存后的证据为只读，只能通过启封回到 `active`，且启封必须记录原因。
5. 移交是两阶段：先 `active -> in_transfer`，再 `in_transfer -> active` 并更新保管人。
6. `disposed` 与 `tampered` 是终态。
7. 每次证据的状态变化或访问都追加一条保管链记录。
8. 访问证据要求经办人密级不低于证据密级。

## 3. 状态机

### 3.1 证据状态

```text
                        +-----------+
                  +---->|  pending  |（已建证，待采集内容）
                  |     +-----------+
                  |           | collect（写入内容并计算哈希）
                  |           v
                  |     +-----------+  submit  +-----------+
                  |     | submitted |-------->| reviewing |（审核中）
                  |     +-----------+         +-----------+
                  |           ^                   |    |
                  |     resubmit |          approve|    | reject
                  |           |                   v    |
                  |     +-----------+          +-----------+  activate
                  |     | rejected  |          |  active   |<---------+
                  |     +-----------+          +-----------+          |
                  |                               |    |             |
                  |                         seal  |    | transfer    | receive/return
                  |                               v    v             |
                  |                         +-----------+  +-------------+
                  |                         |  sealed   |  | in_transfer |
                  |                         +-----------+  +-------------+
                  |                               |              |
                  |                               +----- dispose -+
                  |                                     v
                  |                              +-----------+
                  |                              | disposed  |（终态）
                  |                              +-----------+
                  |
                  |  integrity mismatch
                  +----> +-----------+
                         | tampered  |（终态，隔离）
                         +-----------+
```

终态：`disposed`、`tampered`。

### 3.2 采集任务状态

```text
pending -> in_progress -> awaiting_review -> completed
    |            |               |
    +----- cancelled <----------+（审核驳回回到 in_progress）
```

## 4. 端到端工作流

### 4.1 证据采集与入库（create → collect → submit → review → activate）

1. 办案民警创建案件与采集任务。
2. 民警执行任务，提交证据：写入内容到对象存储、计算 SHA-256、生成证据编号、状态 `pending`。
3. 补充/确认内容后提交审核，`pending -> submitted -> reviewing`。
4. 审核人判定通过（`reviewing -> active`）或驳回（`reviewing -> rejected`），驳回后可重新提交（`rejected -> reviewing`）。
5. 采集任务随证据入库完成（`awaiting_review -> completed`）。

### 4.2 保管链记录（chain of custody）

1. 每次访问、提交、审核、封存、启封、移交、处置、校验都追加一条保管链记录。
2. 记录包含动作、来源/目标保管人、经办人、当时内容哈希、时间戳。
3. 通过证据编号可完整回溯证据从采集到处置的全部流转。

### 4.3 完整性校验与篡改处置（periodic hash check → tamper）

1. 后台调度器或手动触发完整性扫描。
2. 对非终态证据重新读取内容并计算哈希，与登记哈希比对。
3. 一致则记录一次 `integrity_check`（结果正常）；不一致则把证据推进到 `tampered` 并记录异常。

### 4.4 封存与启封（seal → read-only → unseal）

1. 对 `active` 证据封存，`active -> sealed`，记录封存时间与保管链。
2. 封存后证据只读，无法提交/审核/移交/处置。
3. 需要继续处理时，经办人提交原因启封，`sealed -> active` 并记录保管链。

### 4.5 移交（two-phase transfer）

1. 当前保管人发起移交到另一名民警，`active -> in_transfer`，记录 `transfer_out`。
2. 接收方确认接收，`in_transfer -> active`，更新保管人，记录 `transfer_in`。

### 4.6 保留与处置（retention → dispose）

1. 保留策略按证据类型定义最短/最长保留天数与处置审批要求。
2. 定期评估各证据是否满足保留期限、是否到期待处置。
3. 到期证据由经办人发起处置，`active/sealed -> disposed`，如需审批则校验审批人。

## 5. 失败行为

- 非法状态转移：返回冲突错误，不改动数据。
- 密级不足的访问：返回 403，不泄露证据内容。
- 完整性校验发现不一致：推进到 `tampered` 并记录，不自动恢复。
- 处置需审批而未提供审批人：返回校验错误。
- 对象存储读取失败：记录错误日志，跳过该条证据，不中断整批扫描。
- 配置校验失败：进程启动即退出并输出原因。

## 6. 包/模块归属

模块路径：`evidence`（仅标准库，适配离线构建）。

```text
cmd/evidence          可执行入口、装配与优雅停机
internal/config       配置加载与校验
internal/clock        可注入时钟接口
internal/idgen        随机 ID 生成
internal/hashutil     SHA-256 计算
internal/blobstore    证据内容对象存储接口 + 内存实现
internal/domain       实体、状态机、密级与不变量
internal/service      用例编排（采集/审核/封存/移交/处置/校验/保留/访问控制）
internal/store        持久化接口 + 内存实现 + 存储错误
internal/api          HTTP 传输、DTO、校验、中间件与错误映射
internal/scheduler    后台完整性扫描调度
```

依赖方向：`api -> service -> domain/store/blobstore/hashutil`，`scheduler -> service`。稳定业务规则（`domain`）位于内层。

## 7. 持久化模型与迁移策略

基线采用**进程内内存存储**，理由：

- 评测基线重点在状态机、保管链与完整性/密级规则，存储隔离在 `internal/store` 接口之后；
- 离线环境无法拉取第三方数据库驱动，内存实现保证 `go build/test/vet` 完全离线可用；
- 后续可无侵入替换为 SQLite/Postgres。

证据内容单独抽象为 `internal/blobstore`，与元数据分离，便于替换为真实对象存储。迁移策略：当前无外部 schema，引入持久化后端时以版本化迁移脚本维护表结构并保证可重复执行。

## 8. API 契约

统一前缀 `/api/v1`，JSON 请求/响应，错误格式 `{"error":{"code":"...","message":"..."}}`。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz`、`/readyz` | 存活/就绪探针 |
| POST | `/api/v1/officers` | 创建民警 |
| GET | `/api/v1/officers` | 民警列表 |
| POST | `/api/v1/cases` | 创建案件 |
| GET | `/api/v1/cases` | 案件列表 |
| GET | `/api/v1/cases/{id}` | 案件详情 |
| POST | `/api/v1/tasks` | 创建采集任务 |
| GET | `/api/v1/tasks` | 任务列表 |
| POST | `/api/v1/tasks/{id}/start` | 开始任务 |
| POST | `/api/v1/tasks/{id}/cancel` | 撤销任务 |
| POST | `/api/v1/evidence` | 采集证据 |
| GET | `/api/v1/evidence` | 证据列表 |
| GET | `/api/v1/evidence/{id}` | 证据详情 |
| POST | `/api/v1/evidence/{id}/access` | 访问证据（密级校验 + 保管链） |
| POST | `/api/v1/evidence/{id}/submit` | 提交审核 |
| POST | `/api/v1/evidence/{id}/review` | 审核（通过/驳回） |
| POST | `/api/v1/evidence/{id}/seal` | 封存 |
| POST | `/api/v1/evidence/{id}/unseal` | 启封 |
| POST | `/api/v1/evidence/{id}/transfer` | 发起移交 |
| POST | `/api/v1/evidence/{id}/transfer/complete` | 确认接收 |
| POST | `/api/v1/evidence/{id}/dispose` | 处置 |
| POST | `/api/v1/retention` | 创建保留策略 |
| GET | `/api/v1/retention` | 保留策略列表 |
| GET | `/api/v1/retention/evaluate` | 保留评估 |
| POST | `/api/v1/integrity/scan` | 手动完整性扫描 |
| GET | `/api/v1/custody` | 保管链记录查询 |

## 9. 并发、幂等与校验

- 存储层使用读写锁串行化状态转移，避免竞争。
- 完整性扫描幂等：状态未变化时不产生额外保管链，重复扫描无副作用。
- 封存/移交/处置重复操作返回冲突错误。
- 输入校验在传输层与领域层双层执行。
- 后台扫描与 API 共享同一存储，通过锁保证一致性。

## 10. 测试计划与运行方式

覆盖：密级排序、证据/任务状态机、保管链追加、完整性校验（含篡改）、封存/启封/移交/处置编排、密级访问控制、保留评估、存储并发与唯一约束、API 路由与错误映射。

运行：

```powershell
go test ./... -count=1
go vet ./...
go build ./...
gofmt -l .
```

测试使用假时钟与内存存储，保证确定性与隔离性，不依赖外部服务。

## 11. 实现切片

1. 基础设施：`config`、`clock`、`idgen`、`hashutil`、`blobstore`、`store`。
2. 领域层：`domain` 实体、密级、状态机与不变量。
3. 用例编排：`service` 的采集/审核/封存/移交/处置/校验/保留/访问控制。
4. 传输层：`api` 路由、DTO、校验、中间件、错误映射。
5. 调度与装配：`scheduler`、`cmd/evidence` 入口与优雅停机。

## 12. 非功能性说明

- 结构化日志（`log/slog`），不泄露证据内容与哈希以外的敏感信息。
- 优雅停机：SIGINT/SIGTERM 触发时取消调度器、关闭 HTTP 服务。
- 默认配置安全（本机监听、扫描周期可配置），`.env.example` 提供示例。
