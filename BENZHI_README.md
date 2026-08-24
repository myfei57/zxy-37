# PredMain 工业设备预测性维护平台

PredMain 面向工厂旋转设备（电机、泵、风机）的预测性维护平台：采集器按采样周期
落盘振动与温度原始读数，特征工程从窗口原始波形计算 RMS、峰值与频带能量，健康
评分模型按特征给出健康分，趋势基线追踪劣化过程，告警规则按评分触发并升级，
维护计划按当前趋势生成检修建议，特征配额与全链路审计保证容量和可追溯性。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/predmain -addr :8080 -data ./data
```

健康检查：`curl http://localhost:8080/healthz`

控制台页面：`/devices`、`/features`、`/models`、`/alerts`。

## Docker

```bash
bash build_benzhi_docker.sh predmain linux/amd64
docker run --rm -p 8080:8080 predmain bash -c 'go run ./cmd/predmain -addr :8080 -data /tmp/data'
```
