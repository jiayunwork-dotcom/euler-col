# euler-col：轴压杆 Euler 屈曲与 Perry–Robertson 缺陷核算命令行工具

euler-col 读入轴压杆的长度、截面惯性矩、截面积、弹性模量、屈服强度、端部约束系数 K 与 Perry 缺陷系数 a（JSON），核算欧拉临界载荷 Pcr=π²EI/(KL)²、长细比 λ、Perry 缺陷折减后的设计承载力与控制模式。

## 构建 / 运行 / 测试

```text
go build ./...
go run . buck example/pinned-ipe.json
go test ./...
```

其他子命令见项目 `README.md`：`check`、`design`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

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
