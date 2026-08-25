基于 Go 实现的 CSPPlant 光热电站镜场与吸热器控制平台项目，一款后端服务，完成镜场追日、吸热器受热、熔盐循环与蒸汽旁路的顺序控制。

# CSPPlant

CSPPlant 是光热电站镜场与吸热器控制平台。它采集镜场辐照度并落盘，按辐照度驱动定日镜追日，把太阳光汇聚到吸热器；吸热器在确认熔盐流量后提升负荷，通过冷热盐罐切换和汽机旁路保护过热工况，并对过温告警、镜面清洗回水与运行审计进行统一管理。控制台提供 mirror、receiver、salt、alarms 四个页面。

## 构建与运行

```bash
go build -mod=vendor ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/cspplant -addr :8080 -data ./data
```

健康检查：`curl http://localhost:8080/healthz`

## Docker

```bash
bash build_benzhi_docker.sh cspplant linux/amd64
docker run --rm -p 8080:8080 cspplant bash -c 'go run ./cmd/cspplant -addr :8080 -data /tmp/data'
```
