# 群雄策 · 社区开发版

**《三国志14》群雄策 MOD 3.17 / S3170.1-R4　｜　社区开发工具与部分玩法源码**

给想继续改《群雄策》的玩家和开发者。这个仓库可以独立编译一套本机编辑器，也能单独修改、测试部分玩法算法。[下载 Windows 版编辑器](https://github.com/chenkayu66/QunXiongCe/releases/latest) · [下载源码 ZIP](https://github.com/chenkayu66/QunXiongCe/archive/refs/heads/main.zip) · [提交反馈](https://github.com/chenkayu66/QunXiongCe/issues)

| 你想做的事 | 从哪里开始 | 结果 |
|---|---|---|
| 调整 AI、内政、军事、人事或外交 | 参数方案 → 搜索「电脑金钱基础倍率」 | 导出独立的 `.ckyai` 副本，保留既有格式 |
| 调整原版界面和天气 | 选择「含界面与天气」，或打开自有完整参数包 | 另存界面缩放、声音、天气等选项 |
| 调整个性效果 | 打开已有的 `CKY_personality_effects.ini` | 修改已绑定的数值，另存副本 |
| 修改武将、城市、战法等 | [剧本表操作](studio/README.md#剧本表) | 读取原编辑器导出的表，只输出改过的单元格 |
| 改变 AI 的决策 | [玩法代码与修改示例](rules/README.md) | 重新编译，用相同输入比较决策前后差异 |

## 五分钟跑起来

在 Windows 64 位上使用 Go 1.23.12。根目录包含 `go.mod`，构建只使用标准库，不需要游戏文件。

```powershell
go test -count=1 ./...
go build -trimpath -o QXC-Studio.exe ./studio
.\QXC-Studio.exe
```

把终端显示的本机网址复制到浏览器，在使用时保持终端开启。退出按 Ctrl+C。服务只监听本机，每次启动端口可能不同。

1. 搜索「电脑金钱基础倍率」，把 250 改成 280，点「导出副本」。再打开下载的文件，确认仍为 280。
2. 打开「AI 试算」，点击「计算决策」。默认示例中，2 号负责募兵，1 号负责训练，3 号负责内政，城内可调出 12,000 人。
3. 把试算中的城市现有兵力从 24,000 改到 30,000。容量仍为 40,000 时，空缺刚好一万，募兵官变为空缺。

## 接手范围

- **可以用于原版的输出**包括已有参数方案、个性表副本，以及供 4.65-AUD28 对应页面导入的增量 CSV。请先在自己的副本中验证。
- **可以改源码的部分**包括官职排序、募兵和训练人选、内政补位、结盟判断、守备预留、年龄曲线、班底、军团效率、战法概率，还有原面板的分组、搜索、分页和部分显示逻辑。
- **仍缺少的部分**包括完整的游戏内窗口、进程接入、实际指令执行、部分政治事件结算和原生剧本文件读写。自行改过的 Go 算法只影响本工具与主动调用它的程序。单凭这个仓库不能重建完整游戏内 MOD。

### 代码导航

| 模块 | 入口 |
|---|---|
| 编辑器、构建和批量操作 | [使用指南](studio/README.md) · [程序入口](studio/main.go) · [网页](studio/editor.html) · [交互](studio/workbench.js) |
| 方案、注册表与天气 | [方案封装](studio/bundle.go) · [注册表](studio/r4_parameter_registry.go) · [原版分组](studio/panel_r4.go) · [界面设置](studio/overlay.go) |
| 剧本和个性 | [增量表](studio/scenario.go) · [列定义](studio/scenario.json) · [个性表](studio/traits.go) |
| 玩法与测试输入 | [独立规则](rules/) · [试算入口](studio/planner.go) · [示例](studio/study.json) · [班底支持度](studio/network_r4.go) |
| 其他独立模块 | [天气显示](weatherui/) · [音量](audio/) · [位图请求队列](bitmapjobs/) |

[版本与已知问题](HISTORY.md) · [署名、分支与维护](NOTICE.md)

