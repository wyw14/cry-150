基于 Go 实现的 BioPressure 项目，一款面向生物安全实验室的压差、气闸、排风与去污联控服务。

服务将区域状态、压力级联、门执行、过滤器读数、去污会话和安全许可组织为同一运行时，并把事件与快照持久化到本地文件。

运行：

```text
go run ./cmd/biopressure
```

默认监听 `127.0.0.1:21250`，提供 `/healthz`、四个运营页面及 `/api` 下的控制和查询接口。可通过 `BIOPRESSURE_ADDR` 和 `BIOPRESSURE_DATA_DIR` 覆盖监听地址与数据目录。
