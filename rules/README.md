# 改一条 AI 规则，验证前后差异

本目录是独立的 Go 包。所有判断都从参数获得信息。调用者负责确认情报、势力关系、任职资格和指令执行条件。试算不会改变游戏。

## 第一次改动

建议在自己的分支中练习，保留原始版本用于对照。在含 `go.mod` 的仓库根目录运行。

```powershell
go run ./studio -plan studio/study.json
go test -count=1 -run TestStaffVacancies ./rules
```

查看输出中的 `Posts`。示例有 40,000 人容量和 24,000 名士兵，缺口为 16,000。原规则下 `Demand` 为 true，`Recruit` 为 2。

在 [officers.go](officers.go) 的 `Staff` 中，将 `c.Capacity-c.Troops > 10000` 改成 `c.Capacity-c.Troops > 16000`。再运行上面的命令。此时 `Demand` 为 false，`Recruit` 为 0，表示该岗位空缺。旧测试仍按一万的门槛断言，应该能指出这次行为变化。

如果你决定采用新门槛，按新规则更新断言。

1. 在 [decisions_test.go](decisions_test.go) 的 `TestStaffVacancies` 中，容量仍为 30,000。将两组现有兵力改为 13,999 和 14,000，继续分别检查刚超过门槛和恰好等于门槛。
2. 在 [community_test.go](../studio/community_test.go) 的 `TestStudyAndSettings` 中，将原示例岗位条件改成检查 `r.Posts.Demand || r.Posts.Recruit != 0` 时报告失败。保留对训练官、内政官和其他结果的校验。
3. 运行 `go test -count=1 ./...` 和 `go build -trimpath -o QXC-MyBranch.exe ./studio`，用自己的程序再算一次。

这项改动只影响社区程序中的选人建议。若要在游戏中执行该判断，仍需要有权维护宿主的开发者完成接入和实际对照。

## 源码和适用条件

| 入口 | 输入与判断 | 边界 |
|---|---|---|
| [officers.go](officers.go) · `RankOfficers` | P27 功绩计分、文武分类、五种排序方式。同分优先小编号 | 最高功绩取本次传入名单。宿主另行处理官职免疫与身份顺序 |
| [officers.go](officers.go) · `Staff` | RO1、RO2、RP2 选人。先募兵，再训练，再为一个空缺区域选内政官 | 现任非零时应已核实有效。军职优先匹配个性、空闲、能力和小编号。内政保护两个军职，限制兼任 |
| [age_curve_aa1.go](age_curve_aa1.go) 与 [age_people_aa2.go](age_people_aa2.go) | 统率、武力、智力、政治的通用曲线与 12 名武将的专属曲线 | 魅力保持原值。两份 `_data.go` 中的年龄节点应严格递增，通用表保留八个节点 |
| [alliance.go](alliance.go) · `EvaluateAlliance` | DL3 按城数排势力，平手按编号。第一名有五城起，前两名之间禁止结盟。与其他势力结盟时按倍率和共同敌人调整 | 拒绝记录仅作用于同一电脑向对应玩家再次提议，180 天过期。人类选择与电脑概率分开。只处理结盟 |
| [garrison.go](garrison.go) · `DefenseBudget` | MIL85 取原守备需求和半径内敌军之高者。满足 AR1 条件的非本地拦截任务另有一万二千人下限 | `Attackers` 只输入确认敌对且有效的部队。情报缺失时可调出数为零。`TreatyFloor` 由调用者确认双向同盟与委任条件 |
| [garrison.go](garrison.go) · `ReliefFormation` | FD1 从可用阵形 1 至 6 中取最高评分，平手保留最先出现的候选 | 调用方提供可用性与评分。全部不可用时返回 0 |
| [cohort.go](../studio/cohort.go) 与 [network_r4.go](../studio/network_r4.go) | 都督班底按每位成员的共事月数、相性、亲爱、亲属及厌恶计算，汇总后取连续稳定度 | 亲爱从成员指向都督。厌恶取消支持。收益以基点计算，100 基点等于 1%。主军团开关独立 |
| [corps.go](corps.go)、[district.go](district.go) 与 [critical.go](critical.go) | 直辖城数、军团效率、战法暴击 | 单位和输入例子见 [example_test.go](example_test.go) |

## 换成自己的输入

复制 [study.json](../studio/study.json)，也可以从浏览器的「AI 试算」保存输入 JSON。文件使用 UTF-8。`Candidates`、`Alliance`、`Garrison`、`Cohort` 可以单独提供。`City` 配合候选人使用。示例中的城防和任用是两组独立输入，可以分别调节兵力。

- `Candidates` 的 `ID` 不重复。`Born` 或 `Year` 填 0 时跳过年龄曲线。`Ageless` 用于无年龄、尚未成熟等不应调整的情形。`RecruitTrait` 和 `TrainingTrait` 代表相应有效个性，`Areas` 和 `Extra` 表示已任区域数与额外名额。
- `Mode` 从 0 到 4 依次为综合、武职、文职、统率与功绩、政治与功绩。`City.RecruitID` 和 `City.TrainingID` 为有效现任的编号。募兵主能力读取方案选项。
- `Alliance.Forces` 传入所有参加排位的有效势力及城数。`LastRefusal` 可选，含 `Target` 与 `Day`。天子限制剩余天数通过 `ImperialDays` 传入。`Roll` 为 −1 表示此步骤无需抽取。`Propose` 只指提议阶段是否通过。
- `Cohort.Members` 每项的 `Bond` 可以填 `none`、`like`、`parent`、`spouse` 或 `sworn`。相性用 0 至 150。人员关系、有效月份与资格由调用者给出。
- `-plan` 只输出试算结果，`-in` 可带入参数包，`-changes` 可临时覆盖参数。例如 `go run ./studio -in my.ckyai -plan my-study.json`。导出输入文件不含方案本身，复算时请同时保留所用方案。
