基于 Go 实现的警务证据采集 Web 服务项目，一款管理证据登记、审核、保管链、完整性校验和保留处置的后端产品。

# 警务证据采集系统评测环境

## 构建镜像

```bash
./build_benzhi_docker.sh police-evidence-eval linux/amd64
```

如需验证另一架构：

```bash
./build_benzhi_docker.sh police-evidence-eval-arm64 linux/arm64
```

## 进入环境

```bash
docker run --rm -it police-evidence-eval bash
```

## 构建、运行与测试

```bash
go build ./...
go test ./... -count=1
go run ./cmd/evidence
```
