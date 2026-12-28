# arc-skills

简体中文 · [English](README.en.md)

三个可以独立使用的 Codex Skill：`clean-code` 判断一项改动是否值得合并，`code-refactoring` 帮你在不改变行为的前提下修改实现，`ddd` 把业务规则落实到技术方案或可运行的项目中。

## 选哪个 Skill？

| 你的任务 | 入口 | 你会得到什么 |
| --- | --- | --- |
| 评审 diff、PR 或缺少测试的旧代码 | [clean-code](clean-code/SKILL.md) | 默认只读。先给合并意见，再区分有证据的阻塞项、可选建议和仍需确认的问题。 |
| 拆分长函数、搬移职责、简化分支 | [code-refactoring](code-refactoring/SKILL.md) | 先固定返回值、错误和副作用，再逐步修改并验证。只要方案时不改代码。 |
| 把非 DDD 项目迁移到 DDD、从 PRD 生成方案，或初始化项目 | [ddd](ddd/SKILL.md) | [渐进迁移路径](ddd/references/migrate.md)、[需求到验收的设计方案](ddd/references/prd-design.md)，或[可运行的四层 Go 项目](ddd/references/initialize.md)。 |

## 在 Codex 中使用

```sh
git clone https://github.com/zeusbee/arc-skills.git
cd arc-skills
```

无需安装即可试用：在此目录打开 Codex，在对话中引用对应的 `SKILL.md`。如果要在另一个项目中反复使用，可将选中的**整个 Skill 目录**复制到目标项目的 `.agents/skills/` 下，保留 `references/`、`assets/` 等配套文件，不要覆盖同名 Skill。让 Codex 从目标项目加载后，可以用 `$clean-code`、`$code-refactoring` 或 `$ddd` 调用。

可直接改写的提示词：

- **评审**：「按 `clean-code/SKILL.md` 评审下面的 diff。先给合并结论；如果认为是回归，给出一组能区分新旧行为的输入。」
- **重构**：「按 `code-refactoring/SKILL.md` 拆分下面的批处理函数。保留通知顺序、失败后停止的位置和已成功的计数。」
- **设计**：「按 `ddd/SKILL.md` 把下面的工单认领 PRD 转成技术方案。说明两人同时认领时谁能成功，列出 PRD 没有确定的规则。先不写代码。」

## 运行离线示例

以下命令从仓库根目录执行，可按需选用。示例不需要访问外部服务。

**评审与重构。** 有 Python 3 或 Go 工具链即可运行对应练习：

```sh
python3 clean-code/references/examples/python/pick_list_seam.py -v
go test -count=1 -v code-refactoring/references/examples/restock_test.go
```

Python 应报告 `Ran 3 tests` 和 `OK`：即使处理条数正确，漏打标签也能被发现。Go 应报告 `PASS`：同一组断言验证了原实现和两个重构阶段的通知顺序与失败行为。另有 [Go、Python、Java、TypeScript、C++、SQL 评审示例](clean-code/references/examples/README.md)。

**初始化 DDD 项目。** 需要 Python 3.8+ 和 Go 1.20+；`helpdesk-demo` 必须不存在，初始化器不会覆盖已有目录。

```sh
python3 ddd/scripts/init_go.py ./helpdesk-demo --module example.com/team/helpdesk &&
  (cd helpdesk-demo && go test ./... && go run ./cmd/desk)
```

测试通过后，CLI 输出 `case-42 claimed by agent-7`。这次认领贯穿用户接口、应用、领域、基础设施四层。仓储只在当前进程的内存中保存数据，没有数据库、鉴权或跨副本事务；它是可执行的建模示例，不是可直接上线的工单服务。
