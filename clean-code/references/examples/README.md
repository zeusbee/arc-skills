# 多语言整洁代码评审示例

先选契约，再选语言。下表六个反例把有问题的实现和最小修法放在一起，让相同输入走两遍。它们是离线评审样例，不连接服务，不是业务实现模板。

| 语言 / 位置 | 需要修改：触发条件 → 可观察后果 | 最小修法；什么情况下不应报这个问题 |
| --- | --- | --- |
| [Go · `planReadErrorBefore`](go/plan_error_test.go) | 调用方约定用 `errors.Is` 区分“套餐不存在”和读取故障。加上下文时用 `%v`，日志看起来没变，但调用方认不出原错误。 | 用 `%w` 保留错误链，验证目标错误和无关错误。如果 API 明确不暴露底层错误类型，不要把 `%v` 一律改成 `%w`。 |
| [Python · `invoice_labels_before`](python/invoice_labels.py) | 默认 `CNY`，一条 `USD` 订单后跟一条无币种订单；循环复用了上一轮变量，第二张账单错标为 `USD`。 | 每条订单独立取默认值；若契约规定空币种继承前值，则先确认需求，不能照搬修法。 |
| [Java · `snapshotBefore`](java/LabelSnapshot.java) | 调用方保留了标签快照，随后修改源列表。只读视图禁止通过视图写入，却让历史标签跟着变化。 | 列表元素为非空且不可变的 `String`，用 `List.copyOf` 即可。若需要的是实时只读视图，原写法反而正确。 |
| [TypeScript · `retriesBefore`](typescript/retry-count.mts) | `0` 表示关闭重试；用 `value \|\| 3` 处理缺省，会把显式关闭改成重试三次。 | 用 `??` 仅为 `null`、`undefined` 兜底。若零本就非法，应按配置契约校验输入，而不是机械替换运算符。 |
| [C++ · `stockBefore`](cpp/stock_lookup.cpp) | 查询缺失 SKU 应返回零且不能登记 SKU。`map[key]` 的返回值正确，但查询后库存目录多了一行。 | 通过 `const` 引用和 `find` 查询，同时验证结果与目录内容。若动作本来是“查询或创建”，插入则不是缺陷。 |
| [SQL · `orders_before`](sql/order_counts.sql) | 报表要求所有客户出现一次，包括零订单客户。`LEFT JOIN` 后 `COUNT(*)` 把占位行也算成订单，零变为一。 | 统计右表非空订单主键 `COUNT(orders.id)`；不要改成会丢失零订单客户的 `INNER JOIN`。若指标是连接后的行数，`COUNT(*)` 没错。 |

**本地验证**：从本工作区根目录执行 `cd clean-code/references/examples`，选一条命令即可，无需安装第三方包。除 SQL 直接展示结果外，其余用例同时验证反例的实际行为和修后的契约，成功退出不代表反例正确。

| 工具链 | 命令 | 可观察结果 |
| --- | --- | --- |
| Go 1.13+ | `go test -v go/plan_error_test.go` | 缺失、无关错误与成功三种情况均 `PASS` |
| Python 3.6+ | `python3 python/invoice_labels.py` | `unittest` 输出 `OK` |
| JDK 11+ | `java java/LabelSnapshot.java` | `before=[draft, sent]; after=[draft]` |
| Node.js 22.18+（原生运行可擦除 TS 类型） | `node typescript/retry-count.mts` | `explicit zero: before=3, after=0` |
| C++17 编译器（POSIX shell） | `out=$(mktemp -d) && c++ -std=c++17 cpp/stock_lookup.cpp -o "$out/stock_lookup" && "$out/stock_lookup"` | `missing lookup: before size=2, after size=1` |
| SQLite 3 CLI | `sqlite3 -header -column :memory: < sql/order_counts.sql` | 客户 `quiet` 的 `orders_before / orders_after` 为 `1 / 0`，`regular` 为 `2 / 2` |

**行为已经正确时**：运行 `python3 python/delivery_policy.py -v`。这份[小步重构练习](python/delivery_policy.py)验证购物车、结算和徽标在原实现、中间态、完成态都遵循同一条款，同时保留独立的财务门槛。预期 `Ran 2 tests`、`OK`。为什么一处重复值得消除、另一处应该保留，见[评审意见对照](../review-example.md)。

**旧行为还没有测试时**：运行 `python3 python/pick_list_seam.py -v`。这份[特征测试练习](python/pick_list_seam.py)在旧、新公共入口观察标签文本和错误，同时验证可替换的输出器。预期 `Ran 3 tests`、`OK`。如何选择观察位置而不 mock 整个系统，见[遗留代码评审指南](../legacy-changes.md)。
