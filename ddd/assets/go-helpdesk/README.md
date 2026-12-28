# 工单受理：认领一张工单

这是模块 `example.com/ddd/helpdesk` 的离线四层示例。工单 ID 确定实体身份；负责人为空表示未认领。同人重试不改变归属，另一人不能覆盖。CLI 可传示例标识，不提供鉴权；真实入口应从可信身份上下文获取认领人。

```text
cmd/desk/                              装配根：选择仓储、注入用例、启动 CLI
internal/intake/
    interfaces/cli/                    用户接口层：解析参数、呈现结果
    application/                       应用层：认领命令、结果与用例编排
    domain/                            领域层：工单聚合、标识、业务错误与仓储契约
    infrastructure/memory/             基础设施层：原子更新的内存仓储
```

依赖方向是 `interfaces/cli → application → domain` 和 `infrastructure/memory → domain`。运行时由应用通过仓储契约发起更新，聚合判定能否认领，仓储只在成功时提交。将来接入数据库，只替换基础设施实现与装配，不把 SQL 放进用例。

```sh
go test ./...
go test -race ./...
go run ./cmd/desk
go run ./cmd/desk case-42 agent-8
```

两次运行分别输出 `case-42 claimed by agent-7` 和 `case-42 claimed by agent-8`。每个进程都创建一张新的未认领工单；同进程竞争同一张工单的行为由并发测试验证。若改为多副本服务，需实现真正的存储事务并重新跑并发契约测试；本例没有数据库、网络、持久化和消息投递。
