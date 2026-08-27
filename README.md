# FITS Transient Pipeline

纯Go FITS天文图像校准和瞬变检测服务。系统流式解析FITS HDU与大端像素，执行偏置/暗场/平场和坏像素校准、sigma-clipped背景网格、Gaussian卷积源检测、连通域测量、TAN WCS、分块星表匹配、参考图像相减及候选证据输出。

## 启动

```sh
go run ./cmd/server -config configs/local.yaml
```

HTTP监听`18337`。`/healthz`、`/readyz`和`/metrics`无需认证；`/v1`使用`Authorization: Bearer development-token`。配置可由`FITS_LISTEN`、`FITS_DATA_DIR`和`FITS_TOKEN`覆盖。

## 完整流程

```sh
go run ./cmd/fits-simulator -output /tmp/reference.fits
go run ./cmd/fits-simulator -output /tmp/science.fits -transient
./scripts/smoke.sh
```

模拟器生成64x64、BITPIX=16、标准2880字节块对齐且带TAN WCS的真实FITS。参考图包含两个恒星，科学图额外包含一个瞬变源。上传端点保存原始字节到受限文件对象存储后重新打开解析，避免依赖请求内存副本。处理响应列出`fits_parse`、`calibration`、`difference`、`background`和`wcs_tan`证据，候选坐标和SNR均由像素计算产生。

## 算法边界

FITS支持BITPIX 8/16/32/64/-32/-64、NAXIS、多HDU、BSCALE/BZERO和BLANK。读取器逐样本解码并执行内存预算。当前配准为已对齐曝光的identity模型，PSF接口为identity；响应明确记录这两个步骤，不把它们描述为生产级亚像素配准或PSF匹配。差分可执行光度总量缩放，本地默认关闭以便保留瞬变通量。

背景以16像素网格进行三轮sigma clipping。检测先卷积，再按局部背景和噪声阈值生成掩膜，使用8邻域连通域测量质心、峰值、通量和SNR。TAN实现正反变换和反经线归一化；星表按天空分块，仅搜索附近单元并使用球面角距离精排。

## 任务恢复

任务存放于`data/jobs.json`，更新通过临时文件原子发布。任务包含优先级、租约、最大尝试、checkpoint、取消和错误。服务重启后，过期`running`租约可再次被`/v1/jobs/run`获取；失败在尝试耗尽前回到`pending`。像素正文不写PostgreSQL，迁移仅保存观测元数据、版本、任务、候选和证据索引。

## 质量门禁

```sh
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

OpenAPI位于`api/openapi.yaml`，gRPC流式导入与任务流契约位于`api/pipeline.proto`。核心依赖通过接口和构造函数注入，存储与计算传播`context.Context`，基础设施错误使用`%w`包装，服务使用`slog`结构化日志和优雅关闭。
