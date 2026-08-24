# abrams-fc：水灰比–抗压强度核算命令行工具

`abrams-fc` 从 JSON 算例读取水灰比、水泥强度等级与龄期，用 Abrams 或 Bolomey 公式计算 28 天抗压强度，再按 ACI 式龄期曲线折算到指定龄期，输出 f_c、龄期系数与是否达到设计标号。预置算例 `example/c30-0p5.json`。

## 构建 / 运行 / 测试

```text
go build ./...
go run . strength example/c30-0p5.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
