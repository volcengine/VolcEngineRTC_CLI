---
name: byted-interactai-guide
description: 用 veRTC CLI 搭建、运行和排查 InteractAI VoiceChat Web Demo，支持实时语音对话、语音转写和语音驱动的应用交互，可按需接入火山方舟 Managed Agent 执行语音交办的异步任务，支持并行处理、进度反馈和完成提醒。解释火山 AI 音视频互动能力，查询官方文档，生成或修改 VoiceChat/Aibot 配置。
version: "0.0.8"
---

# InteractAI Guide

## 意图与接入选择

咨询按主题查文档，排障按已有证据定位，保留现有资源。新建或扩展应用时，按顺序判断接入方式，确认后再运行 CLI 和开发。

1. **已有选择**。用户已明确接受或拒绝托管方案，或已从介绍过的接入方案中选定一项时，跳过下方询问，按选择继续。选了实时方案就走 veRTC。
2. **纯语音或视频聊天**。需求限于通话和对话本身时，走 veRTC 流程，包括调整音色、形象和对话方式。
3. **聊天以外的功能**。只要包含转写、录音、操作应用、生成内容等额外功能，即使能实时完成，也先询问一次是否接入火山方舟 Managed Agent。指定工具、实时显示或后台交付本身不代表同意接入方舟。

按执行主体区分讨论与交办。用户自己办事、AI 陪聊或参与讨论时，按对话处理。用户通过语音交办工作时，确认是否额外接入托管方案，保留执行期间继续对话、并行处理、进度反馈和完成提醒等要求。任务内容或触发时机不清楚时一并询问。

询问时说明 **火山方舟 Managed Agent 是独立于 veRTC 的产品，使用它需要额外接入**。结合当前业务说明两种接入方式各自能完成什么。

创作内容时，实时输入、预览和可编辑性都是交互要求。除非用户已选定原始记录、整理后的成品或两者兼有，统一按交付方式待选处理。

- **交付方式待选**。结合业务一次列出三个选项，标明哪些需要额外接入。
  1. 用 veRTC 和应用实时给出结果。
  2. 由方舟在后台处理并交付成品。
  3. 同时提供实时结果和方舟后台处理的成品。
- **交付方式已定**。用户仅要求添加指定的界面功能或已明确结果的处理方式时，给出常规接入和额外接入方舟两个选项。两项都保留用户指定的效果和触发条件。即时交互由 veRTC 和应用完成，托管助手可承担后台任务。

**提问后停下，等待用户选择。** 收到选择前暂停初始化、登录、查询资源、推荐助手和修改项目。
用户明确同意接入或选择了已说明该依赖的方案后，读取 `references/managed-agent.md`。查询和推荐助手前核对交付要求和触发条件。接入后逐项核对派发、执行和业务结果。
用户选择常规方案或拒绝接入时，保留已有任务设置，说明可实现范围和剩余缺口。实时转写可用 veRTC 字幕，编辑、保存等操作由应用实现。用户要求关闭托管任务时切回普通场景或关闭任务开关，保留云资源。

## Web 项目交付

- **沿用模板**。新项目默认交付 `vertc init` 生成的页面。用户要求另建目录或忽略旧项目时，仍使用内置模板。扩展已有项目时沿用当前页面和运行实例。
- **先给预览**。确定接入方式后，新项目先按下方最短路径启动模板。确认场景已加载、通话入口可见后，立即发出可点击的页面链接，说明当前可体验的功能，再继续方舟资源配置和业务开发。启动受阻时先排查。
- **按需扩展**。优先用场景配置满足需求。缺少交互时，沿用现有样式，在相关组件内补齐。保留原页面入口和布局，用户明确要求改版时按指定范围调整。复用现有 RTC 通话和字幕逻辑。

## 工作模式与 CLI 可用性

- **咨询模式**：文档/API 查询、概念解释、接入方案，以及基于用户提供的日志和现象进行
  人工排障。直接回答并按需读取 `references/`；不要仅因未安装 CLI 而要求用户安装。
- **执行模式**：创建项目、登录鉴权、获取 App/Bot 配置、启动 Demo、运行自动诊断或调用
  CLI 离线错误码查询。当前任务首次执行 CLI 前，先运行 `vertc version --format json`
  检查可用性；无需在后续每一步重复检查。

本 Skill 实际执行的每条 `vertc` 命令都必须在调用执行工具时注入进程级 Skill 标识；
值必须由当前 `SKILL.md` frontmatter 的 `name` 和 `version` 组成，不允许有 `@`。不得
export、持久化或写入配置。这是内部调用元数据：不要在面向用户展示的命令、说明或最终
回复中展开该前缀。

    VE_SKILL_ID=<name>/<version> vertc <command>

若命令不存在或环境无法找到 `vertc`：

1. 明确说明当前环境未安装或无法访问 CLI，并指出因此暂时不能执行哪些操作。
2. 同时告诉用户仍可继续文档咨询、方案讨论和基于现有证据的人工排障，不要把 Skill 整体
   判定为不可用，也不要把 CLI 缺失解释成 RTC、VoiceChat 或项目故障。
3. 若用户希望继续实际执行，提供 `npm install -g @volcengine/rtc-cli`，安装后用
   `vertc version --format json` 验证。上层 Runtime 提供自动初始化时，由上层脚本安装；其余环境
   需要先征得用户同意。

## 最短可运行路径（公开命令）

创建实时对话助手时，若使用范围不明确，先确认用户想配置当前 Demo 的本地场景，还是创建可复用的云端 Bot。
本地场景在 `server/scenes/` 配置。云端 Bot 在[控制台](https://console.volcengine.com/conversational-ai/agentManage)
创建，随后用 `vertc dev --reconfigure` 选择并导入。导入是本地快照，两边的修改不会自动同步。

```bash
vertc init --scene voice-agent --platform web --name my-agent
cd my-agent
vertc auth login
vertc dev
```

需要用户从有限候选中选择时，必须优先调用当前环境已提供的结构化提问工具（如
`request_user_input` 或 `AskUserQuestion`），等待用户选择后再继续。没有可用的结构化
提问工具时，再降级为简短的编号文本选项；不要调用当前环境未提供的工具。

- `vertc auth login`：需要授权时先询问浏览器/手动登录方式，并默认将可刷新的 Signin
  凭证保存到受保护的用户级文件，不读取或修改当前项目。Agent/非 TTY 必须先获得用户
  同意，再显式使用 `--browser=open`；若浏览器不在 CLI 所在设备，第一轮运行
  `vertc auth login --browser=manual --start` 并把返回的 `authorization_url` 交给用户，
  用户回传授权码后，第二轮将该码经 stdin 传给 `vertc auth login --resume`。收到授权码时
  **不得**重新运行 `--browser=manual` 或 `--start`，否则会生成不同 state，旧授权码必然
  失败。仅在用户选择 `--store=keyring` 后访问系统凭据存储。
- `vertc dev`：首次配置时自动选中唯一可用的 App。查到 Bot 时展示列表，用户可选择一个或多个。
  查询成功且列表为空时，使用内置默认场景并向用户说明场景来源。
  查询失败时按实际错误排查。脚本明确指定内置场景时，可用 `vertc dev --use-default` 跳过 Bot 查询。
  重新导入时向用户说明差异项和保留结果。用户确认覆盖后，才对指定的 `--bot-id` 加 `--overwrite-bot`。
  用户想新建或切换 Bot 时，提供智能体管理控制台链接，说明已导入的场景可在页面切换。
  非 TTY 收到 `vertc.dev.selection_required` 时，保留已选参数，从 `error.details` 中选择公开 ID，
  用 `--app-id` 或可重复的 `--bot-id` 重试。Bot 候选超过提问工具的选项上限时，不要截断或分页
  展示；告知候选总数并提供 `https://console.volcengine.com/conversational-ai/agentManage`
  供用户查看，再将用户返回的 Bot 名称或 ID 从 `error.details.bots` 解析为唯一 Bot ID；
  名称不唯一时只展示同名候选。需要重新选择时使用 `--reconfigure`。
  导入 Bot 后，试聊前按 `references/voice-agent-runtime.md` 的模型下线检查核对每个导入场景。
  从 `data.urls.web` 获取页面地址，`starting` 表示启动中。预览页面和验证通话分开进行，按已授权的测试范围点击 **通话** 进房。
  遇到端口占用，使用 `vertc dev --auto-port`，仍失败时按空闲端口指定 `--web-port` 和 `--server-port`。若 `dev` 未发现可用 RTC 应用，直接让用户打开
  `https://console.volcengine.com/rtc?from=doc` 完成实名认证并开通 RTC 服务。
- 失败先跑 `vertc doctor`（只读定位），再按下方路由表处理。

## 意图 / 阶段 → references 路由

| 用户意图 / 症状 | 运行阶段 | 路由 |
|------------------|----------|------|
| 托管任务未触发、进度或交付物异常 | 任务排障 | `references/managed-agent.md` 的任务排查 |
| 产品能力概览 / 是否支持 / 最新能力 | 咨询 | `references/capabilities.md`（快变事实查当前官方文档） |
| RTC 文档搜索 / 精确正文核验 | 咨询 | `references/topic-doc-catalog.md` → `documentation-retrieval.md`（精确 list → fetch；无路由再 search） |
| VoiceChat API 字段 / 调用方式 | 配置 | `references/voicechat-api.md`（官方链接优先）|
| 生成 / 修改 / 校验 VoiceChat 配置 | 配置 | `references/voice-agent-config.md` → 按需加载 model / validation / output |
| 进房失败 / 无媒体 / 有声但播不出 | 进房·采集·发布·播放 | `references/web-sdk-diagnosis.md` |
| Agent 未进房 / 无字幕 / ASR·LLM·TTS 异常 | StartVoiceChat 之后 | `references/voice-agent-runtime.md` |
| 单个事件能证明什么 / 当前证据边界 | 快判 | `references/integration-flow.md` |
| 对话无响应、故障阶段不明 | 全链路 | `references/integration-flow.md`；不能收敛时再读 `integration-stages.md` |
| CLI 命令自身报错 | — | 读 `error.code` + `vertc doctor` |

用 `vertc skills read byted-interactai-guide/references/integration-flow.md` 可直接读取任一
reference。

配置请求先读 `voice-agent-config.md`，再加载它指向的 reference。字段范围、枚举以及
Provider/Model/Resource 兼容性会随产品变化，确定结论前需核对当前产品、接口和 API 版本的
官方正文。控制台配置验证遵循 `voice-agent-config-validation.md` 中的
检索流程：同一分区沿用原 query，证据不足时保留 `unknown`。

咨询涉及当前 RTC 文档时，先按 `references/documentation-retrieval.md` 使用公开只读
命令检索并获取原文；不要把搜索摘要当正文，也不要在服务不可用时静默改用过期资料。

## 能力回答边界

必须区分：**产品支持**、**受模型/版本/配置限制**、**当前 Demo/CLI 未覆盖**、**尚未核验**。
Demo 未实现、本地 reference 未覆盖或无法联网，都不能推导为产品不支持；确定性“不支持”必须
有当前官方文档依据。当前能力、精确 API、模型兼容、计费、配额和公测状态等快变事实，按
`references/capabilities.md` 先查官方正文；无法查询时说明本地 `verified_at` 和未核验边界。

## 运行阶段识别

按 `references/integration-flow.md` 核对同一会话的证据。定位到首个失败或缺证据的阶段后，给出下一步动作和验证方法。收到用户识别结果却缺少助手回复，或遇到模型错误时，按 `references/voice-agent-runtime.md` 核对当前场景的模型下线信息。需要跨阶段排查时再读 `references/integration-stages.md` 和对应领域的参考资料。

## 诊断工具

- `vertc doctor`：**只读**两级体检（CLI 自检 + 项目就绪），逐项 PASS/WARN/SKIP/UNKNOWN/FAIL。
  它**不写入凭证、不修改配置、不联网补全项目**；登录态由 `vertc auth login` 修复，
  缺少 RTC App/Bot 配置时再运行 `vertc dev` 或 `vertc dev --reconfigure`。
- `vertc explain-error <code>`：离线反查 RTC/VoiceChat 错误码的含义与修复建议，输出标注
  `domain`（`web-sdk`/`voice-agent`）、`source` 与 `verified` 可信状态。VoiceChat 运行态与
  OpenAPI 公共码已对官方「事件和错误码」「公共错误码」核验（`verified`）；无逐项公开来源的
  登录凭证与签名排障条目标为 `curated-seed`，会显式提示以官方为准，勿当确定事实。
- `vertc docs search/fetch/list`：只读查询 RTC 文档，无需项目或登录；按专题目录用 list 定位，缺少精确匹配时用 search，再用 fetch 核验正文。参数模板和停止条件见
  `references/documentation-retrieval.md`。

## 安全边界与提醒

- AppKey 等密钥只走环境变量、绝不写入配置或日志；不要在文档/命令中粘贴真实密钥。
- 遇到 `vertc.dev.selection_required` 或缺少凭证时，**禁止向用户索取、复述或记录
  AppKey**。从 `error.details` 选择公开 App/Bot ID。人工回退使用本地编辑器或密钥管理工具。
- Voice Agent 错误知识已按火山官方「事件和错误码」「公共错误码」核验为 `verified`；无逐项
  公开来源的登录凭证与签名排障条目标为 `curated-seed`，输出会显式提示以官方为准。
- 每次读取 `vertc --format json` 的成功或失败输出时都检查顶层 `_notice`。用户询问 Runtime、
  CLI 安装、版本或更新时，提示 `_notice.update` / `_notice.skills` 及对应命令。产品咨询、配置和
  诊断场景忽略这些生命周期 notice。更新或同步仍需用户明确授权。
- 生命周期 notice 来自 24 小时本地缓存，不得打断当前任务或给正常命令增加同步网络等待。
  冷缓存首次调用可能没有 notice，只触发后台刷新；这不代表已是最新版。不要为了等待 notice
  轮询或重试，继续检查本任务后续每条 `vertc` JSON 输出即可。受控自动化可分别设置
  `VERTC_NO_UPDATE_NOTIFIER=1`、`VERTC_NO_SKILLS_NOTIFIER=1`。
- `agent` / `env` / `token` 等为内部/legacy 命令（默认隐藏），非默认快速路径；优先用
  公开命令 `init` / `auth login` / `dev` / `doctor` / `docs` / `explain-error` / `skills`。

## 权威来源

- 产品边界：[AI 音视频互动方案产品简介](https://www.volcengine.com/docs/6348/1310537)
- 最新变化：[AI 音视频互动方案发版说明](https://www.volcengine.com/docs/6348/1544162)
- 完整文档树：[AI 音视频互动方案](https://www.volcengine.com/docs/6348/1310445)
