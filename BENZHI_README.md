# euler-col：Go 轴压杆 Euler 屈曲与 Perry–Robertson 缺陷核算服务（HTTP API + 命令行）

输入杆长、截面惯性矩、截面积、弹性模量、屈服强度、端部约束系数 K 与 Perry 缺陷系数，核算欧拉临界载荷 Pcr、长细比、Perry 折减设计承载力与控制模式。

## 构建 / 运行 / 测试

```text
go build ./...
./euler-col serve :8080
curl -s http://127.0.0.1:8080/health
curl -s -X POST http://127.0.0.1:8080/api/buck -d @example/pinned-ipe.json
./euler-col buck example/pinned-ipe.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name euler-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port euler-b14 8080 | cut -d: -f2)/health
docker rm -f euler-b14
```
