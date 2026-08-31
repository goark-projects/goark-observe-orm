# Goark Observe ORM

[中文说明](README.zh-CN.md)

`goark.dev/observe-orm` provides observability instrumentation for `goark.dev/orm`.

This repository implements Goark ORM observation points using the lightweight contracts from `goark.dev/observe`. It turns ORM execution metadata into traces, metrics, and structured events without forcing the ORM core to depend on exporter SDKs.

## Module

```bash
go get goark.dev/observe-orm
```

GitHub repository:

```text
github.com/goark-projects/goark-observe-orm
```

## Scope

- Instrument Goark ORM session and statement execution paths.
- Emit bounded metrics for command type, namespace, statement identity, outcome, and latency.
- Create spans around ORM operations with sanitized attributes.
- Avoid logging raw SQL parameters or full SQL by default.

## Boundary

`goark.dev/orm` owns ORM behavior and observation hooks. `goark.dev/observe-orm` implements those hooks and depends on both `goark.dev/orm` and `goark.dev/observe`. The ORM core must not depend on this module.

## License

Apache-2.0
