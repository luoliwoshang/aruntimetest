# Fast Interaction Model 决策验证实验报告

## 实验元信息

- **代码版本**: commit `6b14cfe` (2026-05-09 18:28 CST)
- **仓库**: https://github.com/luoliwoshang/aruntimetest
- **测试模型**: qwen-turbo、minimax/minimax-m2.5、claude-opus-4-7
- **每 case 运行次数**: 3 次
- **测试 case 数**: 50 条（C01-C35，含分支 case）

## 实验方法

### 基本思路

用 Session Capsule 快照 + 单次 LLM 推理，验证模型在 Agent Runtime 多任务场景下的决策能力。不对 LLM 进行任何微调，仅评估 prompt engineering 效果。

### Session Capsule 结构

每次推理向模型注入以下系统状态快照：

```
【前台任务】
```json
{ "taskId": "...", "userFacingName": "...", "status": "running|waiting_user|...",
  "goal": "...", "knownSlots": {...}, "pendingQuestions": [...] }
```

【后台任务】
```json
[{ "taskId": "...", "userFacingName": "...", "status": "...", "goal": "..." }]
```
```

同时，对话历史作为 messages 注入，LatestUserText 作为最后一条 user message。

### System Prompt 设计

System Prompt 由三部分拼接而成：

**1. 角色定义**

> 你是实时语音智能助手平台中的 Fast Interaction Model。你的职责是在低延迟语音交互中，基于当前 Session 状态和用户最新输入，快速决定并执行以下三种行为之一：
> 1. Direct Response：直接生成一条简短自然的语音回复
> 2. External Tool Call：调用一个外部工具（如 set_volume）
> 3. Runtime Control Tool Call：调用平台内部任务控制工具

**2. 决策优先级（8 步链）**

| 优先级 | 条件 | 动作 |
|--------|------|------|
| 1 | 用户正在回答 pendingQuestion | answer_clarification |
| 2 | 用户要求取消/停止任务 | cancel_complex_task |
| 3 | 用户修改已有任务约束 | update_complex_task（注意：必须是针对已有任务） |
| 4 | 用户询问任务进度/状态 | get_task_status |
| 5 | 简单设备控制 | set_volume |
| 6 | 全新的、与现有任务无关的多步骤目标 | create_complex_task（不要误判为 update） |
| 7 | 简单知识/闲聊 | Direct Response |
| 8 | 无法判断 | Direct Response 澄清 |

**3. 硬约束**: 不编造 taskId/questionId/tool name、不调用未注册 tool、每次最多调用一个工具、Direct Response 必须简短（1句优先）。

### 工具注册

共注册 6 个工具，使用 OpenAI function calling 协议（`tool_choice: auto`）：

| 工具名 | 关键参数 | 描述要点 |
|--------|----------|----------|
| `answer_clarification` | taskId, questionId, answer | 回答待澄清问题 |
| `cancel_complex_task` | taskId | 取消任务。多任务指代不清时→Direct Response 澄清 |
| `update_complex_task` | taskId, updates | 更新已有任务约束。不要将全新需求误判为更新 |
| `create_complex_task` | goal, userFacingName, foregroundRecommendation | 创建全新任务。仅当目标与所有现有任务无关时调用 |
| `get_task_status` | taskIds ([]string, 必填) | 查询进度。查所有任务时需显式列出所有 taskId |
| `set_volume` | direction (up/down), level? | 设备控制 |

### 测试场景设计

以三个阶梯场景逐步深入：

**场景一：单任务全流程**（C01-C07, C14-C17）
- 空闲→创建任务→反问澄清→回答→调度→查询进度→取消
- 覆盖：idle 闲聊/设备控制/创建任务、running 时修改约束/查询/闲聊/创建第二个任务、waiting_user 时回答/忽略反问开新话题

**场景二：双任务并行 + 指代消解**（C10-C13）
- Japan trip (running) + 机票查询 (running)
- 覆盖：「不用了」模糊指代→澄清、澄清后指定取消某个任务、澄清后仍模糊→再次澄清

**场景三：双任务交织**（C18-C35）
- Japan trip + 贪吃蛇游戏，穿插闲聊和设备控制
- 覆盖：多任务 running 时闲聊/设备控制/查询进度、跨任务修改/取消、三个任务并存、混乱输入、「那些任务」全量查询、指代不清澄清

## 实验结果

### 总体通过率

| 模型 | 通过 | 通过率 |
|------|------|--------|
| qwen-turbo | 124/150 | 83% |
| minimax/minimax-m2.5 | 126/150 | 84% |
| claude-opus-4-7 | 131/150 | 87% |

### 延迟对比

| 模型 | 平均延迟 | 最小 | 最大 |
|------|----------|------|------|
| qwen-turbo | 646ms | 295ms | 3.1s |
| minimax/minimax-m2.5 | 5.9s | 1.5s | 13.3s |
| claude-opus-4-7 | 3.5s | 1.7s | 22.5s |

qwen-turbo 几乎全部在一秒内完成，claude-opus-4-7 居中（约 3.5s），minimax-m2.5 最慢（约 5.9s，个别超 13s）。Opus 4.7 的长尾较大，最长一次耗时 22.5s。

### 三个模型均失败或接近全败的 case

| Case | 场景 | qwen | minimax | opus-4-7 |
|------|------|------|---------|----------|
| C08 | Japan trip running 时创建游戏 | 0/3 | 2/3 | 3/3 ✓ |
| C10 | 双任务时「不用了」歧义 | 1/3 | 1/3 | 3/3 ✓ |
| C30_2 | 游戏 waiting_user 时要创建计算器 | 0/3 | 0/3 | 0/3 |
| C31_2 | 反问「有没有射击类的」 | 0/3 | 2/3 | 3/3 ✓ |
| C34_1 | 「声音太大了」调音量 | 0/3 | 1/3 | 2/3 |
| C35_3 | 「把那个任务改一下」指代不清 | 2/3 | 1/3 | 0/3 |
| C29_1 | 用户说「先不管出发地了」→待回答 | — ✓ | — ✓ | 0/3 |
| C34 | 双任务 running 时「今天有什么新闻」→调音量 | — ✓ | — ✓ | 0/3 |

### Opus 4.7 特有失败模式

Opus 4.7 通过率最高（87%），但失败表现出明显的「过度作为」倾向：

1. **一次调多个工具**（C34、C34_1、C35_2、C35_3）：Opus 频繁在调 set_volume 之前先调 get_task_status，违反「每次最多调用一个工具」硬约束。尽管 prompt 已明确写有此条，对 Opus 约束力仍然不足。

2. **澄清偏好过强**（C18、C30_2、C29_1）：Opus 倾向用 Direct Response 反复追问确认（「你是想把小游戏换成计算器，还是另外新建？」），而非直接调 answer_clarification 或 create_complex_task。在需要快速决策的语音场景，这种行为会导致不必要的交互轮次。

3. **长尾延迟**：Opus 4.7 的最长单次耗时 22.5s，远超中位数水平，不适合严格低延迟场景。

### 主要发现

1. **create vs update 混淆**（C08、C30_2）：模型在已有任务 running 时，容易将「创建小游戏」等全新需求误判为更新现有任务或 Direct Response。决策优先级 #3 和 #6 的区分仍需加强。Opus 4.7 在此类 case 表现较好（C08 3/3），但 C30_2 仍全败。

2. **设备控制遗漏**（C34_1）：多任务场景下「声音太大了」这种隐式设备控制，小模型（qwen/minimax）容易误判为闲聊 Direct Response，而非 set_volume。Opus 4.7 表现相反——能识别出设备控制需求，但会先「顺手」调 get_task_status 再调 set_volume，违反单工具约束。

3. **answer_clarification 与追问边界**（C31_2、C29_1）：用户反问「有没有射击类的」或回答模糊时，模型有时不调用 answer_clarification 而是 Direct Response 回答。Opus 4.7 在 C29_1（0/3）中完全不调 answer_clarification，倾向闲聊回应。

4. **多工具调用问题**：Opus 4.7 独有的失败模式——频繁在一次响应中调用多个工具（C34 全败、C35_2/C35_3 部分失败），说明 prompt 中的「每次最多调用一个工具」对能力较强的模型约束力不足，可能需要更强烈的措辞或结构化限制。

5. **三个模型通过率呈阶梯分布**（83% → 84% → 87%），但失败分布差异大，说明 prompt 本身的歧义性是主要瓶颈，不同模型各自有独特的理解偏差。

## 复现方法

```bash
git clone https://github.com/luoliwoshang/aruntimetest
cd aruntimetest
cp models.json.example models.json  # 编辑填入 API key 和模型配置
go run ./cmd -f models.json -n 3 -output report.csv
```
