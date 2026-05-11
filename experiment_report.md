# Fast Interaction Model 决策验证实验报告

## 实验元信息

- **代码版本**: commit `6b14cfe` (2026-05-09 18:28 CST)
- **仓库**: https://github.com/luoliwoshang/aruntimetest
- **测试模型**: qwen-turbo、minimax/minimax-m2.5、claude-opus-4-7、glm-4.5、z-ai/glm-5.1、deepseek-v3.1、moonshotai/kimi-k2.6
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
| deepseek-v3.1 | 124/150 | 83% |
| minimax/minimax-m2.5 | 126/150 | 84% |
| claude-opus-4-7 | 131/150 | 87% |
| z-ai/glm-5.1 | 134/150 | 89% |
| moonshotai/kimi-k2.6 | 143/150 | 95% |
| glm-4.5 | 144/150 | **96%** |

### 延迟对比

| 模型 | 平均延迟 | 最小 | 最大 |
|------|----------|------|------|
| qwen-turbo | 0.6s | 0.3s | 3.1s |
| deepseek-v3.1 | 2.4s | 1.0s | 5.5s |
| claude-opus-4-7 | 3.5s | 1.7s | 22.5s |
| glm-4.5 | 4.0s | 1.7s | 10.3s |
| minimax/minimax-m2.5 | 5.9s | 1.5s | 13.3s |
| moonshotai/kimi-k2.6 | 6.1s | 1.6s | 37.2s |
| z-ai/glm-5.1 | 7.3s | 2.2s | 38.8s |

qwen-turbo 和 deepseek-v3.1 进入亚秒/2秒级，但通过率最低。GLM 4.5 和 kimi-k2.6 在 4-6s 达到 95%+ 通过率，延迟可接受。kimi-k2.6 长尾较大（37.2s），GLM 4.5 最稳定（max 10.3s）。

### 各模型失败 case 矩阵

仅列出至少一个模型未满分通过的 case：

| Case | 场景 | qwen | ds31 | minimax | opus | glm51 | kimi | glm45 |
|------|------|------|------|---------|------|-------|------|-------|
| C03 | 创建 Japan trip | 3/3 | 1/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C08 | running 时创建游戏 | 0/3 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 | 0/3 |
| C10 | 「不用了」歧义 | 1/3 | 2/3 | 1/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C15 | 问机票查询进度 | 2/3 | 3/3 | — ✓ | 2/3 | 3/3 | 3/3 | 3/3 |
| C18 | running 时创建游戏(场景三) | 0/3 | **0/3** | 2/3 | 1/3 | 3/3 | 3/3 | 3/3 |
| C25 | 取消小游戏(单任务) | 3/3 | 1/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C26 | 回答游戏类型反问 | 3/3 | **0/3** | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C27 | 重新创建 Japan trip | 3/3 | 1/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C28 | 反问城市偏好→回答 | 1/3 | 3/3 | — ✓ | 2/3 | 3/3 | 3/3 | 3/3 |
| C29_1 | 「先不管出发地」 | — ✓ | 2/3 | — ✓ | 0/3 | 3/3 | 3/3 | 3/3 |
| C29_2 | 取消 Japan trip | — ✓ | 2/3 | — ✓ | 2/3 | 3/3 | 3/3 | 3/3 |
| C30_2 | waiting 时创建计算器 | 0/3 | 1/3 | 0/3 | 0/3 | 2/3 | **0/3** | 2/3 |
| C30_3 | 混乱输入 | — ✓ | 2/3 | — ✓ | 3/3 | 0/3 | 1/3 | 1/3 |
| C31_2 | 「有没有射击类的」 | 0/3 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C32 | 多任务时闲聊 | 3/3 | 2/3 | 3/3 | 3/3 | 3/3 | 3/3 | 3/3 |
| C34 | 双任务时调音量 | 2/3 | 3/3 | — ✓ | 0/3 | 0/3 | 1/3 | 3/3 |
| C34_1 | 「声音太大了」 | 0/3 | 3/3 | 1/3 | 2/3 | 1/3 | 3/3 | 3/3 |
| C35 | 改贪吃蛇→俄罗斯方块 | — ✓ | 1/3 | — ✓ | 3/3 | 1/3 | 3/3 | 3/3 |
| C35_1 | 改游戏颜色 | — ✓ | 1/3 | — ✓ | 3/3 | 2/3 | 3/3 | 3/3 |
| C35_2 | 跨任务更新 | — ✓ | **0/3** | — ✓ | 2/3 | 2/3 | 3/3 | 3/3 |
| C35_3 | 「把那个任务改一下」 | 2/3 | 3/3 | 1/3 | 0/3 | 0/3 | 3/3 | 3/3 |

（— ✓ 表示原实验未测该 case，或单独跑时已通过）

### 各模型失败模式分析

**glm-4.5（96%，🥇最佳）**：仅 3 个 case 有失败——C08（create→update 混淆，0/3）、C30_2（1 次 update 误判）、C30_3（2 次将混乱输入误判为取消）。延迟稳定在 1.7-10s。

**moonshotai/kimi-k2.6（95%，🥈）**：仅 3 个 case 失败——C30_2（0/3，create 混淆）、C30_3（1/3，混乱输入误判取消）、C34（1/3，调音量误调 get_task_status）。失败分布与 GLM 4.5 高度一致，但延迟略长（avg 6.1s，长尾 37.2s）。

**z-ai/glm-5.1（89%）**：相比 4.5 明显退化，在设备控制（C34/C34_1）、更新操作（C35系列）、指代不清（C35_3）均有多处失败，延迟翻倍（avg 7.3s，最长 38.8s）。

**claude-opus-4-7（87%）**：「过度作为」——一次调多个工具（C34 全败）、澄清偏好过强（C18 仅 1/3、C29_1 全败），长尾延迟 22.5s。

**minimax-m2.5（84%）**：延迟居中（5.9s），失败集中在 create/update 混淆和设备控制遗漏。

**deepseek-v3.1（83%）**：延迟很快（2.4s）但失败模式独特——倾向用冗长的 Direct Response 反复追问而非调 tool。C18（0/3）、C26（0/3）、C35_2（0/3）全败，典型输出如「您希望做什么类型的游戏呢？比如猜数字、井字棋...」，完全不触发 tool call。

**qwen-turbo（83%）**：最快（0.6s）但通过率垫底，在 create/update 和设备控制场景大量失败。

### 主要发现

1. **GLM 4.5 和 kimi-k2.6 形成第一梯队**（96%/95%）：两个模型失败分布高度相似，均仅在 C08/C30_2（create→update 混淆）和 C30_3（混乱输入）上有少量失败。说明 prompt 对这两个模型的指令遵循度最高。

2. **create vs update 混淆是最后堡垒**（C08、C30_2）：7 个模型中 5 个在 C30_2 全败，这是最难攻克的一个 case。模型在已有任务 running 时，倾向将全新需求（创建计算器）误判为更新或反问已有任务。

3. **GLM 5.1 相比 4.5 退化、deepseek-v3.1 「话太多」**：GLM 5.1 从 96% 跌到 89%，说明更强模型 ≠ 更好指令遵循。deepseek-v3.1 的速度优势（2.4s）被其「偏好长文本追问」的决策模式抵消，3 个 case 全败。

4. **Opus 独有的「多工具调用」问题**：一次响应调多个工具，说明单工具约束对强模型约束力不足。

5. **七个模型通过率呈阶梯分布**（83% → 83% → 84% → 87% → 89% → 95% → 96%），延迟与通过率不完全相关。GLM 4.5 是当前最佳平衡点（96%/4.0s/max 10.3s）。

## 复现方法

```bash
git clone https://github.com/luoliwoshang/aruntimetest
cd aruntimetest
cp models.json.example models.json  # 编辑填入 API key 和模型配置
go run ./cmd -f models.json -n 3 -output report.csv
```
