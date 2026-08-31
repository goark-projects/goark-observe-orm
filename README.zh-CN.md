# Goark Observe ORM

`goark.dev/observe-orm` 为 `goark.dev/orm` 提供可观测实现。

本仓库基于 `goark.dev/observe` 的轻量契约实现 ORM 观测点，把 ORM 执行元数据转换为 trace、metric 和结构化 event，同时避免 ORM 核心依赖具体 exporter SDK。

## 模块路径

```bash
go get goark.dev/observe-orm
```

GitHub 仓库：

```text
github.com/goark-projects/goark-observe-orm
```

## 职责

- 观测 Goark ORM 的 session 与 statement 执行路径。
- 基于命令类型、namespace、statement 标识、结果和耗时输出低基数指标。
- 围绕 ORM 操作创建 span，并写入经过清洗的属性。
- 默认不记录 SQL 参数，也不记录完整 SQL。

## 边界

`goark.dev/orm` 负责 ORM 行为和观测点定义。`goark.dev/observe-orm` 负责实现这些观测点，并依赖 `goark.dev/orm` 与 `goark.dev/observe`。ORM 核心不能反向依赖本模块。

## 许可证

Apache-2.0
