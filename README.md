# 群雄策 · 社区开发版

**基于 MOD 3.17 / S3170.1-R4　｜　私有审阅稿　｜　尚未授予公开分发许可**

本仓库能编译一套独立的方案编辑器。开发者可以调整 AI、内政、人事、战斗、外交和个性数值，导出 3.17 参数方案或编辑过的个性表，并用离线测试验证结果。完整修改器、游戏进程接入、游戏本体、剧本数据和原版素材不在仓库内。

## 三步试用

在仓库根目录使用 Go 1.23.12，只有标准库依赖。Windows 64 位上依次运行以下命令。

```powershell
go test -count=1 ./...
go build -trimpath -o QXC-Studio.exe ./studio
.\QXC-Studio.exe
```

打开终端里显示的本机网址，保持终端开启。搜索「电脑金钱基础倍率」，将 250 改为 280，点「导出副本」。重新打开导出的文件，确认显示 280。退出时按 Ctrl+C。直接运行 `go run ./studio` 也可以启动编辑器。

## 从哪儿修改

| 目标 | 入口 | 验证 |
|---|---|---|
| 调整原版 MOD 参数 | [方案编辑器](studio/README.md) | 导出 .ckyai 后再打开，核对修改项 |
| AI 变阵倾向、外交拒绝冷却 | [独立策略函数](studio/policy.go) | 修改后运行 TestPolicy，重新编译试算 |
| 叛乱、拥立、继承、共事 | [规则表](studio/politics.json) · [政治校验](studio/r4_political_rule_config.go) | 分档、上下限与联动值校验 |
| AI、内政、招募及人事参数 | [注册表](studio/r4_parameter_registry.go) · [方案结构](studio/r4_settings.go) | TestEveryEditableField 与 TestRoundTrip |
| 个性扩展数值 | [效果定义](studio/effects.json) · [INI 读写](studio/traits.go) | 打开自有个性表，另存并比较 |
| 界面和导入导出 | [界面](studio/editor.html) · [服务](studio/main.go) · [配置包](studio/bundle.go) | TestLocalEditor、TestArchiveLimits |
| 军团效率、直辖城数、战法暴击 | [规则包](rules/) · [两个示例](rules/example_test.go) | go test -v ./rules |
| 天气、声音与缓存 | [天气](weatherui/) · [音量](audio/) · [位图队列](bitmapjobs/) | 原有三个包的单元测试 |

**区分参数和算法。** 编辑已有参数导出的文件供原版相应功能读取。修改本仓库中的 Go 算法只会改变这个独立程序或调用这些库的其他程序。原版游戏不会自动执行你改过的 Go 代码。游戏内效果仍需持有匹配版本的维护者另行验证。

[开发与接手指南](studio/README.md) · [版本与未决问题](HISTORY.md) · [署名与维护](NOTICE.md)
