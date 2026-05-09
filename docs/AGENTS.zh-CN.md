# AGENTS.md 中文翻译

本文档是 `AGENTS.md` 的中文翻译。英文版 `AGENTS.md` 是主协作规约；当两者不一致时，以英文版为准，并应尽快同步本翻译。

## 项目定位

Aura 是一个 AI 驱动的企业办公产品，包含 Go 后端和 Vite/React 前端。产品负责企业租户、身份认证、权限管理、组织架构、用户管理、工作区、即时通讯、文档库、工作流、会议、AI 编排、实时通知、审计和后台作业等能力。

后端使用 Go，并采用 **functional core, imperative shell**：

- Functional core：纯业务规则、领域模型、策略计算、权限判断、状态转换、命令校验和领域事件创建。
- Imperative shell：HTTP 入口、CLI、配置、日志、数据库访问、消息队列、Centrifugo 发布、后台 worker、进程生命周期和外部系统调用。

业务核心必须尽可能无副作用、可测试、可组合。I/O、时间、随机值、网络调用、数据库调用、队列操作、日志和进程信号都属于 shell 或 adapter 层。

## 产品与工程优先级

出现取舍时，按以下优先级决策：

1. 功能需求与用户体验优先。架构、抽象和工具都是为真实工作流服务，不能为了实现方便牺牲用户体验。
2. 代码结构与可维护性是一等要求。模块要内聚，依赖要显式，命名要精确，重复行为要沉淀成可长期维护的组件或服务。
3. 开发难度需要被克服，而不是绕开。请求范围内的困难部分不能用模糊 TODO、占位实现、只适用于 mock 的路径或“以后再做”来替代。
4. 细节最重要。空状态、错误状态、加载状态、权限、国际化、可访问性、实时边界情况和校验规则都是功能的一部分，不是功能之后的装饰。

如果某个捷径会损害产品行为、用户信任、国际化质量或长期可维护性，应选择更完整的实现路径，并记录仍然存在的风险。

## 固定技术选型

除非用户明确变更，采用以下选型：

后端：

- 实时长连接管理：Centrifugo，作为独立实时服务。
- 数据库持久化框架：Ent。
- HTTP 框架：Fiber。
- 日志：zerolog，文件滚动可使用 lumberjack。
- CLI：Cobra。
- 配置管理：Viper。
- 依赖注入：手写构造函数 + composition root。
- 权限数据库：SpiceDB/Authzed，用于关系型权限。
- 消息队列：NATS，同时作为 Centrifugo 的分布式 broker 抓手。
- 测试框架：Ginkgo 和 Gomega。

前端：

- 包管理和 workspace 管理：pnpm。
- 前端构建/开发工具链：Vite、`@vitejs/plugin-react`、`vite build`、`vite preview` 和 Vitest。
- UI 框架：React + TypeScript。
- UI 组件库：Hero Pro；在本项目中默认按 HeroUI Pro / HeroUI React 处理，除非用户指定其他库。
- 样式基础：与 HeroUI 对齐的 Tailwind CSS。
- UI 实现规则：所有可复用 UI 元素和所有视觉效果都必须先组件化，再进入页面。

不引入后端 DI 框架。所有后端组件必须通过显式构造函数声明依赖，并且 `apps/api/internal/app` 必须是唯一的后端进程级 composition root。

## 架构边界

依赖只能从外层指向内层：

```mermaid
flowchart TD
    WEB["apps/web: Vite + React"] --> API["apps/api: Fiber API"]
    WEB --> RTC["Centrifugo client"]
    CMD["apps/api/cmd/aura: Cobra CLI"] --> APP["apps/api/internal/app: composition root"]
    API --> APP
    APP --> CORE["apps/api/internal/core: functional core"]
    APP --> HTTP["apps/api/internal/adapter/http: Fiber"]
    APP --> DB["apps/api/internal/adapter/persistence: Ent"]
    APP --> RT["apps/api/internal/adapter/realtime: Centrifugo API"]
    APP --> MQ["apps/api/internal/adapter/mq: NATS"]
    APP --> PERM["apps/api/internal/adapter/permission: SpiceDB"]
    HTTP --> CORE
    DB --> CORE
    RT --> CORE
    MQ --> CORE
    PERM --> CORE
    APP --> PLATFORM["apps/api/internal/platform: config/log/lifecycle"]
```

核心规则：

- `apps/api/internal/core` 不能 import Fiber、Ent、NATS、Centrifugo SDK、SpiceDB/Authzed SDK、Viper、Cobra、zerolog 或 lumberjack。
- HTTP handler、数据库 repository、消息 consumer、实时 publisher 只能调用 core/application 边界暴露的 command、query、service 或 interface。
- 接口由使用方拥有。core 需要持久化、事件发布或外部能力时，应在 core/application 边界定义小接口，由 adapter 实现。
- 业务状态变化应先表达为 command result 和 domain event。shell 决定是否落库、发布 NATS、发布 Centrifugo 或记录审计。
- 不要把 HTTP context、数据库实体、消息 payload 或基础设施 client 泄漏到业务核心。
- 前端可以调用后端 API，并使用后端签发的 token 连接 Centrifugo。前端不能直接访问 Ent、NATS 或后端 internal adapter。

## 推荐目录结构

初始化项目和新增模块时使用以下结构：

```text
.
├── package.json
├── pnpm-lock.yaml
├── pnpm-workspace.yaml
├── apps/
│   ├── api/
│   │   ├── cmd/
│   │   │   └── aura/
│   │   │       └── main.go
│   │   ├── configs/
│   │   │   ├── app.example.yaml
│   │   │   └── centrifugo.example.yaml
│   │   ├── internal/
│   │   │   ├── app/
│   │   │   │   ├── app.go
│   │   │   │   ├── compose.go
│   │   │   │   ├── lifecycle.go
│   │   │   │   └── run.go
│   │   │   ├── core/
│   │   │   │   ├── shared/
│   │   │   │   ├── tenant/
│   │   │   │   ├── identity/
│   │   │   │   ├── access/
│   │   │   │   ├── organization/
│   │   │   │   ├── user/
│   │   │   │   ├── workspace/
│   │   │   │   ├── messaging/
│   │   │   │   ├── document/
│   │   │   │   ├── workflow/
│   │   │   │   ├── meeting/
│   │   │   │   ├── ai/
│   │   │   │   └── audit/
│   │   │   ├── adapter/
│   │   │   │   ├── http/
│   │   │   │   ├── persistence/
│   │   │   │   ├── realtime/
│   │   │   │   └── mq/
│   │   │   ├── ent/
│   │   │   │   └── schema/
│   │   │   └── platform/
│   │   │       ├── config/
│   │   │       ├── logging/
│   │   │       └── lifecycle/
│   │   ├── migrations/
│   │   └── test/
│   │       ├── integration/
│   │       └── e2e/
│   └── web/
│       ├── index.html
│       ├── package.json
│       ├── vite.config.ts
│       ├── tsconfig.json
│       └── src/
│           ├── main.tsx
│           ├── App.tsx
│           ├── app/
│           │   ├── providers/
│           │   ├── routes/
│           │   └── shell/
│           ├── features/
│           │   ├── auth/
│           │   ├── organization/
│           │   ├── workspace/
│           │   ├── messaging/
│           │   ├── document/
│           │   ├── workflow/
│           │   ├── meeting/
│           │   └── ai/
│           ├── components/
│           │   ├── ui/
│           │   ├── layout/
│           │   ├── feedback/
│           │   └── effects/
│           ├── lib/
│           ├── styles/
│           └── test/
├── packages/
│   ├── ui/
│   ├── api-client/
│   └── config/
└── docs/
    ├── AGENTS.zh-CN.md
    └── log/
```

目录职责：

- `apps/api/cmd/aura` 只处理 CLI 入口、命令注册、配置路径解析和进程退出码。
- `apps/api/internal/app` 负责后端 composition root、进程组装、依赖构造顺序和生命周期启动/停止。
- `apps/api/internal/core` 负责业务模型、用例、纯函数、策略、领域事件和端口接口。
- `apps/api/internal/adapter/http` 负责 Fiber app、路由、middleware、DTO 和 HTTP 错误映射。
- `apps/api/internal/adapter/persistence` 负责 Ent client 封装、repository、事务边界和 schema/migration glue。
- `apps/api/internal/adapter/realtime` 负责 Centrifugo token、channel 命名、publish API、presence/history 封装和实时 adapter 合约。
- `apps/api/internal/adapter/mq` 负责 NATS 连接、subject 命名、publisher、subscriber 和 worker 分发。
- `apps/api/internal/adapter/permission` 负责 SpiceDB/Authzed client 初始化、schema 写入、relationship 写入/删除，以及通过 core-owned port 执行权限检查。
- `apps/api/internal/platform` 负责非业务基础设施：配置、日志、健康检查、优雅关闭和进程信号。
- `apps/web` 负责 Vite React 应用。
- `apps/web/src/app` 负责 provider、路由组合和 app shell 布局。
- `apps/web/src/features` 负责 feature 级页面、状态、API 集成和工作流组件。
- `apps/web/src/components` 负责可复用应用组件；`components/effects` 负责可复用视觉/动效组件。
- `packages/ui` 负责共享 HeroUI Pro 封装、设计 token、可复用 UI primitive 和跨应用视觉效果。
- `packages/api-client` 负责类型化 API client 和前后端 DTO 映射。
- `packages/config` 负责必要的共享前端工具配置。

## Functional Core 规则

core package 应尽可能暴露纯函数或小型 service：

- 输入使用显式参数、command object 或不可变 value object。
- 输出使用 result object、error 和 domain event；不能直接执行副作用。
- 时间、ID、随机值和其他不稳定输入必须作为参数传入，或通过小接口注入。
- 权限控制、租户隔离、工作区边界和 AI 审计要求必须在 core/application 逻辑中表达，不能只依赖 HTTP middleware。
- core 测试不能依赖数据库、NATS、Centrifugo 或文件系统。

状态变更行为可使用以下 result 形态：

```go
type Result[T any] struct {
    Value  T
    Events []Event
}
```

不要把该形态强加给所有函数。只有当状态变化需要 shell 继续发布、持久化或审计时才使用。

## 领域模块化规则

`apps/api/internal/core` 按有界上下文拆分。每个模块拥有自己的 model、command、policy、event、error 和 port interface。跨模块协作必须通过 application/use-case 编排或 domain event 完成。一个领域不能直接修改另一个领域的内部状态。

推荐领域边界：

- `shared`：跨领域稳定 value object，例如 ID、分页、时间范围、审计 actor 引用、租户引用和工作区引用。不得放业务流程。
- `tenant`：租户生命周期、租户配置、套餐/配额、租户隔离规则和租户级功能开关。
- `identity`：登录身份、凭证、会话、SSO/MFA、token 签发和撤销。不要放组织关系或业务权限。
- `access`：权限管理、角色、策略、关系型权限、授权决策和权限审计。use case 必须显式调用权限决策；HTTP middleware 只注入认证上下文。
- `organization`：部门、岗位、团队、成员关系、汇报关系和组织树变更。不要管理登录凭证。
- `user`：用户资料、偏好、状态、头像、个人设置和账号展示信息。不要建模认证会话或组织树。
- `workspace`：工作区、工作区成员、工作区设置、资源归属和协作边界。
- `messaging`：即时通讯会话、频道、消息、已读状态、@ 提及、撤回和消息事件。在线连接和推送交给 Centrifugo adapter。
- `document`：文档库、目录、文件元数据、版本、权限入口、引用关系和文档事件。存储后端通过 port 接入。
- `workflow`：流程定义、流程实例、节点、审批、任务分派、状态流转和超时处理。
- `meeting`：会议预约、参会人、日程、会议纪要、录制/转写引用和会议通知事件。
- `ai`：AI 任务、模型路由意图、工具调用计划、上下文引用、结果归档和 AI 审计事件。
- `audit`：审计事件、合规留痕、操作摘要、追踪查询和留存策略。

领域模块内部推荐结构：

```text
apps/api/internal/core/<domain>/
├── model.go
├── command.go
├── service.go
├── policy.go
├── event.go
├── port.go
└── errors.go
```

领域依赖规则：

- `identity` 证明“是谁”；`access` 决定“是否可以做”；`organization` 描述“在企业中是什么关系”。
- `tenant` 是企业数据的隔离根。跨租户引用默认禁止，除非系统级管理用例明确允许。
- `user` 与 `identity` 分离：用户资料可以独立于凭证和会话生命周期变化。
- `messaging`、`document`、`workflow`、`meeting` 必须始终携带显式 tenant/workspace 上下文。
- 领域之间可以传递稳定 value object、command result 和 domain event。不能传 Ent entity、Fiber context、NATS message 或 Centrifugo payload。
- 如果两个领域需要彼此能力，通过 application 层编排，不要制造循环 import。
- 新增领域模块时，先文档化其拥有的数据、核心不变量、发出的事件和依赖的 port，再补 adapter 和 API。

## Fiber 规则

- Fiber 只属于 HTTP adapter。
- 路由必须按 API 版本和领域分组，例如 `/api/v1/workspaces`。
- handler 负责解析请求、调用 use case、返回响应，不能包含业务规则。
- middleware 处理 request id、tenant id、认证上下文、日志字段、panic recovery、CORS 和限流。
- 不要把 `fiber.Ctx` 传入 core。
- HTTP 错误映射集中处理，不要在每个 handler 中手写状态码分支。

## 前端规则

前端是 Aura 产品的一等部分，不是套在后端外面的演示壳。

工具链规则：

- 所有前端包安装、脚本和 workspace 操作都使用 pnpm。不要引入 npm、Yarn 或 Bun lockfile。
- 端到端使用 Vite 工具链：Vite dev server、`@vitejs/plugin-react`、TypeScript、`vite build`、`vite preview` 和 Vitest。
- 根 `package.json` 只负责 workspace 编排；应用专属脚本放在 `apps/web/package.json`。
- 从仓库根目录运行前端任务时，优先使用 `pnpm --filter web <script>` 形式。
- 除非用户明确变更技术栈，不要引入 Next.js、Remix、CRA 或其他前端框架。

React 规则：

- UI 必须拆成小型、纯净、可复用组件。`App.tsx` 只组合 provider、路由和 shell 布局，不能变成巨型页面组件。
- 组件通过 props 和 hooks 接收数据；避免隐藏的模块级可变状态。
- feature 状态尽量靠近 feature 模块，除非它确实是共享应用状态。
- 路由级和 feature 级页面放在 `apps/web/src/features/<domain>` 下。
- API 访问放在类型化 client/hooks 中，不要写进展示组件。
- 避免不必要 memoization。只有当 memoization、deferred value、transition、dynamic import 能解决具体渲染或 bundle 问题时才使用。

HeroUI Pro 规则：

- HeroUI Pro / HeroUI React 是产品 UI 的默认组件系统。
- HeroUI provider 和 Tailwind 集成放在 `apps/web/src/app/providers` 与 `apps/web/src/styles`。
- 创建自定义控件前，优先使用 HeroUI 组件以及 `packages/ui` 或 `apps/web/src/components/ui` 中的项目级封装。
- 如果 HeroUI 组件需要项目特定 variant，只封装一次为可复用 Aura 组件，不要在各页面散落 class override。
- 保留 HeroUI 的可访问性行为。不要为了视觉方便，用 div 自制控件替换可访问组件。

UI 组件化规则：

- 任何 UI 效果都必须先组件化再使用，包括 glow、blur、reveal、skeleton、empty state、animated status、realtime badge、presence indicator、typing indicator、notification toast、command palette surface、document/workflow visual state。
- 重复 UI 放在 `components/` 或 `packages/ui`；重复业务工作流放在 `features/<domain>/components`。
- 页面文件可以组合组件和绑定数据，但不能包含大块一次性 JSX 来实现可复用界面。
- 优先使用带显式 variant 的稳定组件 API，不要复制粘贴 Tailwind class。
- 视觉效果必须尊重 accessibility 和 `prefers-reduced-motion`。
- 前端领域页面应尽量映射后端有界上下文：auth、organization、workspace、messaging、document、workflow、meeting、AI。

## 国际化规则

Aura 必须从一开始就具备完整国际化支持。

- 至少每个面向用户的产品界面都必须完整支持中国简体中文（`zh-CN`）和英语（`en-US`）。
- 不要在 React 组件、后端响应、校验消息、通知 payload 或邮件中硬编码用户可见字符串。
- 使用稳定的翻译 key，并按领域和功能分组。可行时优先使用类型化 helper 或生成的 key 类型。
- 后端 API 应返回稳定的机器可读错误码和结构化参数；除非是后端拥有的文档或邮件模板，否则前端负责本地化展示文本。
- 实时事件应携带事件类型、资源标识和插值参数，不要携带最终本地化 UI 句子。
- 日期、时间、数字、文件大小、相对时间、复数形式、排序和搜索行为必须尊重当前语言环境。
- UI 布局必须能容纳更长的英文字符串和信息密度较高的中文标签，不能出现裁切、重叠或生硬截断。
- 语言切换不应要求重置全部数据，并应在可行时保留用户当前工作流状态。
- 新功能必须在同一变更中同时补齐 `zh-CN` 和 `en-US` 翻译。部分语言支持不算完成。
- 当 UI 文案或布局变化时，重要用户流程的测试或视觉检查应覆盖两种语言。

## Ent 规则

- Ent schema 放在 `apps/api/internal/ent/schema`，生成代码必须提交。
- 不要手改 Ent 生成代码。
- Ent client、transaction、query builder 不能泄漏进 core。
- schema 变更必须同时更新生成代码、migration 和相关测试。
- repository 负责在 Ent entity 与 core model/DTO 之间转换。
- 跨聚合 transaction 必须在 application/shell 层显式建模，不要隐藏在零散 repository 方法里。

常用生成命令应固定在 Makefile：

```bash
go generate ./...
go run entgo.io/ent/cmd/ent generate ./apps/api/internal/ent/schema
```

## Centrifugo 规则

- Centrifugo 作为独立服务运行。后端通过 HTTP 或 gRPC Server API 发布消息。
- 后端负责 connection token、subscription token、channel 权限和 user/tenant context。
- 除非用户明确要求替换 Centrifugo，不要在 Fiber 中手写 WebSocket 长连接管理。
- channel 名称必须包含 tenant/workspace 边界，例如 `tenant:{tenantID}:workspace:{workspaceID}:notifications`。
- 发布实时消息前，必须确认事件通过了权限控制和租户隔离检查。
- presence、history、private channel 等能力必须通过 realtime adapter 封装，不能散落在业务代码里。

## SpiceDB 权限规则

- SpiceDB 是租户、组织、用户、工作区、即时通讯、文档、工作流、会议和 AI 资源的默认关系型权限数据库。
- `apps/api/internal/core/access` 负责授权对象、relationship 命令、权限请求、错误和小型 store port。SpiceDB client 类型必须留在 `apps/api/internal/adapter/permission`。
- 受保护的状态变更前，业务 use case 必须显式调用 access decision。前端提示不等于授权。
- relationship object type、relation 和 permission 必须使用稳定的 lowercase snake_case 命名。资源 ID 不能包含 `#` 或 `:`。
- 本地 `/api/v1/access/*` 开发 API 只能在 `permission.dev_http_api_enabled=true` 时注册。生产授权应通过 use case，而不是公开 grant/revoke 端点。
- 本地开发可以自动 bootstrap schema；生产 schema 变化必须像 migration 一样经过评审，并保证可回退。

## NATS 规则

- NATS 是默认内部异步消息和 worker 分发系统。
- NATS 也用于多 Centrifugo 实例扩展时的 broker 配置。
- subject 必须遵循稳定命名规范，例如 `aura.{env}.{tenant}.{domain}.{event}`。
- core 只产生 domain event，不能直接发布 NATS。
- NATS message schema 必须版本化，至少包含 `event_id`、`event_type`、`version`、`occurred_at`、`tenant_id` 和 `trace_id`。
- consumer 必须幂等。重复消息不能造成重复业务副作用。

## 配置规则

- Viper 只能用于配置加载层。业务代码接收强类型 config struct。
- 配置优先级：默认值 < 配置文件 < 环境变量 < CLI flag。
- 后端示例配置放在 `apps/api/configs/*.example.yaml`。前端环境变量示例放在 `apps/web/.env.example`。禁止提交真实密钥。
- 环境变量使用 `AURA_` 前缀。
- 外部依赖地址、凭证路径、超时、重试、日志级别、Centrifugo 设置和 NATS 设置都必须可配置。

## 日志规则

- 使用 zerolog 输出结构化日志。
- 默认日志输出到 stdout。生产环境可通过 lumberjack 增加本地滚动文件输出。
- 优先包含这些日志字段：`request_id`、`trace_id`、`tenant_id`、`actor_id`、`workspace_id` 和 `component`。
- 不要记录 token、密钥、密码、完整 prompt、敏感文档内容或个人隐私数据。
- core 不能依赖 logger。core 返回结构化 error 或 event，由 shell 记录日志。

## 依赖装配规则

- 依赖注入使用手写构造函数。不要使用 Wire、Fx、Dig、samber/do 或运行时 service locator。
- `apps/api/internal/app` 是唯一后端 composition root。它负责读取配置、创建基础设施 client、构造 repository、构造 use case、创建 HTTP app、创建 worker 和创建 realtime publisher。
- 构造函数必须显式声明依赖。不能读取全局配置、读取环境变量或创建隐藏连接。
- 接口由使用方拥有。构造函数应接收小接口并返回具体类型。
- 不要把 container、registry、factory map 或全局 app object 传入 core、adapter 或 use case。
- 构造函数只做轻量对象组装和参数校验。不能启动 goroutine、监听端口、订阅 NATS、连接外部服务或运行 migration。
- 外部连接、后台任务、HTTP 监听和优雅关闭属于显式 lifecycle runner。
- 依赖图复杂时，按模块拆分 composition，例如 `compose_persistence.go`、`compose_http.go` 和 `compose_worker.go`，但仍保持手写装配。

## Cobra CLI 规则

至少保留这些命令边界：

- `aura serve`：启动 HTTP API、worker 和必要后台任务。
- `aura migrate`：运行数据库 migration。
- `aura worker`：只启动异步 consumer。
- `aura config validate`：校验配置文件。
- `aura version`：输出版本、commit 和构建时间。

Cobra command 只解析参数并调用 application runner，不能直接访问数据库、队列或业务 service。

## 测试规则

测试使用 Ginkgo 和 Gomega：

- Core：纯单元测试，快速且无外部依赖。
- Adapter：使用 fake/mock port 或集成测试验证 Fiber、Ent、NATS、Centrifugo wrapper。
- Integration：可以依赖本地服务或容器，但必须通过 build tag 或独立命令隔离。
- End-to-end：验证关键流程，例如登录、创建工作区、触发 AI 任务、发布实时通知和审计落库。
- 国际化：当文案、布局、校验或通知变化时，重要用户流程需要在 `zh-CN` 和 `en-US` 下验证。

测试风格：

- 测试行为和边界，不测试框架内部细节。
- 不要用 `time.Sleep` 等待异步行为；使用可控时钟、Gomega `Eventually` 或显式同步点。
- 每个 bug 修复都应包含一个修复前失败、修复后通过的测试。

常用命令：

```bash
go test ./...
ginkgo -r
gofmt -s -w .
pnpm --filter web dev
pnpm --filter web build
pnpm --filter web test
```

## AI 办公领域约束

企业办公行为默认必须多租户、可审计：

- 每个核心对象都必须显式属于某个 tenant，适用时也必须属于某个 workspace。
- AI 操作必须可按 actor、输入摘要、模型路由、工具调用、输出目的地和审计事件追踪。
- 长任务必须可恢复、可取消、可重试，并能通过 Centrifugo 推送状态。
- 权限检查必须在 use-case 层发生。HTTP middleware 只做认证和粗粒度上下文注入。
- 文档、任务、会话、消息和 AI 结果不能建模为单用户专属数据。

## 变更工作流

修改项目时：

1. 先阅读本文档和相关 package README/注释。
2. 判断改动属于 core、adapter、platform 还是 app wiring。
3. 先修改 core 行为和测试，再连接 adapter 与 wiring。
4. Ent schema 变化时重新生成代码。
5. 配置变化时更新 `apps/api/configs/*.example.yaml` 或 `apps/web/.env.example`。
6. 后端外部行为变化时补充 Ginkgo/Gomega 测试。
7. 前端逻辑和组件行为变化时补充 Vitest/component 测试。
8. 每个变化的用户可见字符串都要新增或更新 `zh-CN` 和 `en-US` 翻译。
9. 运行格式化和相关测试。

不要做无关重构、依赖升级、目录移动或配置格式变化。

## 会话日志工作流

每轮对话或工作会话结束时，在 `docs/log/` 下创建或更新一份 Markdown 日志。

规则：

- 文件名使用本地时间：`YYYY-MM-DD-HHMM-brief-topic.md`。
- 日志默认使用中文，除非用户另有要求。
- 记录用户的问题/请求、助手的回答或决策、修改的文件、执行的命令、验证结果和后续事项。
- 如果本轮没有文件变更，也要记录重要架构决策或回答。
- 将 `docs/log/` 视为追加式项目历史。不要删除或重写旧日志，除非是在同一会话内纠正事实错误。

推荐模板：

```markdown
# YYYY-MM-DD HH:mm - Topic

## User Requests

- ...

## Answers And Decisions

- ...

## Changes Made

- ...

## Validation

- ...

## Follow-ups

- ...
```

## 文档规则

- `AGENTS.md` 是英文主协作规约。
- 当 `AGENTS.md` 变化时，同步更新中文翻译 `docs/AGENTS.zh-CN.md`。
- `docs/log/*.md` 是本地会话日志，默认不提交；保留 `docs/log/.gitkeep` 以确保目录存在。
- Go 导出类型、函数和接口必须使用英文 godoc 风格注释。
- 复杂业务决策写入 `docs/`，不要只藏在代码注释里。
- 新增带有边界、生命周期或异步语义的模块时，在 package comment 或项目文档中说明这些语义。

## 参考资料

- Centrifugo: https://github.com/centrifugal/centrifugo 和 https://centrifugal.dev/
- Ent: https://entgo.io/
- Fiber: https://gofiber.io/
- zerolog: https://github.com/rs/zerolog
- lumberjack: https://github.com/natefinch/lumberjack
- Cobra: https://cobra.dev/
- Viper: https://github.com/spf13/viper
- SpiceDB: https://authzed.com/spicedb
- Authzed Go client: https://github.com/authzed/authzed-go
- NATS: https://nats.io/
- Ginkgo: https://onsi.github.io/ginkgo/
- Gomega: https://onsi.github.io/gomega/
- Vite: https://vite.dev/
- React: https://react.dev/
- HeroUI: https://www.heroui.com/
- pnpm: https://pnpm.io/
