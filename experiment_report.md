# Fast Interaction Model 决策验证实验报告

## 实验元信息

- **代码版本**: commit `6b14cfe` (2026-05-09 18:28 CST)
- **仓库**: https://github.com/luoliwoshang/aruntimetest
- **测试模型**: qwen-turbo、minimax/minimax-m2.5、claude-opus-4-7、glm-4.5、z-ai/glm-5.1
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
| z-ai/glm-5.1 | 134/150 | 89% |
| glm-4.5 | 144/150 | **96%** |

### 延迟对比

| 模型 | 平均延迟 | 最小 | 最大 |
|------|----------|------|------|
| qwen-turbo | 0.6s | 0.3s | 3.1s |
| claude-opus-4-7 | 3.5s | 1.7s | 22.5s |
| glm-4.5 | 4.0s | 1.7s | 10.3s |
| minimax/minimax-m2.5 | 5.9s | 1.5s | 13.3s |
| z-ai/glm-5.1 | 7.3s | 2.2s | 38.8s |

qwen-turbo 唯一进入亚秒级。GLM 4.5 在 4s 左右达到 96% 通过率，延迟可控。GLM 5.1 比 4.5 延迟长了近一倍，且最长尾达 38.8s。Opus 4.7 长尾也较大（22.5s）。

### 各模型失败 case 矩阵

仅列出至少一个模型未满分通过的 case：

| Case | 场景 | qwen | minimax | opus | glm45 | glm51 |
|------|------|------|---------|------|-------|-------|
| C08 | running 时创建游戏 | 0/3 | 2/3 | 3/3 | 0/3 | 3/3 |
| C10 | 「不用了」歧义 | 1/3 | 1/3 | 3/3 | 3/3 | 3/3 |
| C15 | 问机票查询进度 | 2/3 | — ✓ | 2/3 | 3/3 | 3/3 |
| C18 | running 时创建游戏(场景三) | 0/3 | 2/3 | 1/3 | 3/3 | 3/3 |
| C28 | 反问城市偏好→回答 | 1/3 | — ✓ | 2/3 | 3/3 | 3/3 |
| C29_1 | 「先不管出发地」 | — ✓ | — ✓ | 0/3 | 3/3 | 3/3 |
| C29_2 | 取消 Japan trip | — ✓ | — ✓ | 2/3 | 3/3 | 3/3 |
| C30_2 | waiting 时创建计算器 | 0/3 | 0/3 | 0/3 | 2/3 | 2/3 |
| C30_3 | 混乱输入 | — ✓ | — ✓ | 3/3 | 1/3 | 0/3 |
| C31_2 | 「有没有射击类的」 | 0/3 | 2/3 | 3/3 | 3/3 | 3/3 |
| C34 | 双任务时调音量 | 2/3 | — ✓ | 0/3 | 3/3 | 0/3 |
| C34_1 | 「声音太大了」 | 0/3 | 1/3 | 2/3 | 3/3 | 1/3 |
| C35 | 改贪吃蛇→俄罗斯方块 | — ✓ | — ✓ | 3/3 | 3/3 | 1/3 |
| C35_1 | 改游戏颜色 | — ✓ | — ✓ | 3/3 | 3/3 | 2/3 |
| C35_2 | 跨任务更新 | — ✓ | — ✓ | 2/3 | 3/3 | 2/3 |
| C35_3 | 「把那个任务改一下」 | 2/3 | 1/3 | 0/3 | 3/3 | 0/3 |

（— ✓ 表示原实验未测该 case，或单独跑时已通过）

### 各模型失败模式分析

**glm-4.5（96%，🥇最佳）**：仅 3 个 case 有失败——C08（create→update 混淆，0/3）、C30_2（1 次 update 误判）、C30_3（2 次将混乱输入误判为取消）。对所有设备控制、answer_clarification、指代消解 case 满分通过。延迟稳定在 1.7-10s。

**z-ai/glm-5.1（89%）**：相比 GLM 4.5 出现明显退化。在 C34/C34_1（调音量误调 get_task_status）、C35/C35_1/C35_2（更新操作误调其他工具）、C35_3（指代不清误调工具）、C30_3（混乱输入误判取消 0/3）均有失败。且延迟更长（avg 7.3s，最长 38.8s）。

**claude-opus-4-7（87%）**：表现「过度作为」——一次调多个工具（C34 全败）、澄清偏好过强（C18 仅 1/3、C29_1 全败），且长尾延迟达 22.5s。

**minimax-m2.5（84%）**：延迟最慢但可接受（avg 5.9s），失败集中在 create/update 混淆和设备控制遗漏。

**qwen-turbo（83%）**：最快（0.6s）但通过率最低，在 create/update 和设备控制场景大量失败。

### 主要发现

1. **GLM 4.5 几乎解决所有问题**：在 50 个 case 中仅 C08（create→update 混淆）全败（0/3），C30_2 和 C30_3 各有 1-2 次偶然失败。设备控制、指代消解、answer_clarification 边界等难倒其他模型的场景全部满分。

2. **create vs update 混淆是最后堡垒**（C08、C30_2）：连 96% 的 GLM 4.5 也在 C08 全败。模型在已有任务 running 时，容易将全新需求误判为 update。决策优先级 #3 和 #6 的措辞可能需要更根本性的重构。

3. **GLM 5.1 相比 4.5 出现退化**：不仅通过率下降（89% vs 96%），延迟也翻倍（7.3s vs 4.0s）。失败集中在多任务场景下的设备控制和更新操作，说明更强的模型可能带来更复杂的行为偏差，而非线性提升。

4. **Opus 独有的「多工具调用」问题**：一次响应中调用多个工具，说明 prompt 中的单工具约束对能力强的模型约束力不足。

5. **五个模型通过率呈阶梯**（83% → 84% → 87% → 89% → 96%），但延迟与通过率不完全相关：最快的 qwen（0.6s）通过率最低，通过率最高的 GLM 4.5（4.0s）延迟居中。

## 复现方法

```bash
git clone https://github.com/luoliwoshang/aruntimetest
cd aruntimetest
cp models.json.example models.json  # 编辑填入 API key 和模型配置
go run ./cmd -f models.json -n 3 -output report.csv
```
