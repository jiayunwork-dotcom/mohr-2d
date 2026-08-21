# mohr-2d

mohr-2d 是平面应力状态的主应力、摩尔圆与摩尔–库仑破坏判定内核：输入 σx、σy、τxy 三个应力分量，命令行算出主应力 σ1≥σ2、主方向 θp、圆半径 R（=最大剪应力），并给出若干 θ 平面上的 (σn, τ) 供抽查；再输入黏聚力 c 与内摩擦角 φ，判断应力圆与破坏线是否相交或相切，输出破坏与否与余量。

## 构建 / 运行 / 测试

```text
go build ./...     # 编译
go run . principal example/tension-shear.json
go test ./...      # 测试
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
