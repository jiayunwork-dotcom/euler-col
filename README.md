# euler-col

euler-col 是一个轴压杆 Euler 屈曲与 Perry–Robertson 缺陷核算命令行工具。用户以 JSON 给出一根等截面直杆的长度、绕失稳轴的截面惯性矩、截面积、弹性模量、屈服强度、端部约束系数 K 与 Perry 初始缺陷系数 a，工具核算三组量：欧拉临界载荷 Pcr=π²EI/(KL)²、长细比 λ=KL/r（r=sqrt(I/A)）与极限长细比 λ0=π√(E/fy)，以及 Perry 缺陷折减后的设计承载力 Pdesign 和承载控制模式。短柱（λ≤λ0，欧拉应力不低于屈服强度）由材料屈服封顶，长柱（λ>λ0）按 η=a(λ−λ0) 折减，缺陷系数 a=0 时承载力精确回到欧拉结果。它是压杆稳定核算内核，不做钢结构 BIM、不画一阶弯矩图、也不做动力逐步积分。

## 用法

```text
go run . buck example/pinned-ipe.json
```

`buck` 打印完整核算报表（几何、欧拉、Perry 缺陷、折减承载力与控制模式）。其它子命令：

```text
euler-col check <算例.json>             交叉规则自查（L×2 / K×2 / I×2 / a=0）
euler-col design <算例.json> <目标kN>   反求满足目标承载力的截面惯性矩
euler-col version                      打印版本
euler-col help                         显示帮助
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/pinned-ipe.json | euler-col buck -
```

### 算例格式

`example/pinned-ipe.json` 是预置的 IPE200 弱轴两端铰算例（L=3000 mm，K=1，a=0.002），可直接运行，Pcr 应对上 π²EI/L²：

```json
{
  "name": "pinned IPE200 column (weak axis)",
  "length": 3000.0,
  "moment_inertia": 1420000.0,
  "area": 2850.0,
  "elastic_modulus": 210000.0,
  "yield_strength": 235.0,
  "effective_length_factor": 1.0,
  "perry_imperfection": 0.002
}
```

- `length` 杆长 L（mm）、`moment_inertia` 绕失稳轴惯性矩 I（mm⁴）、`area` 截面积 A（mm²）、`elastic_modulus` 弹性模量 E（MPa）、`yield_strength` 屈服强度 fy（MPa），都必须为正。
- `effective_length_factor` 端部约束系数 K，必须为正；K=0.5 两端固接、K=0.7 一端固一端铰、K=1.0 两端铰、K=2.0 一端固一端自由。
- `perry_imperfection` Perry 缺陷系数 a，必须非负；a=0 表示无初始缺陷，承载力回到欧拉。
- `name` 可选，仅用于展示。

`example/yield-ipe.json`（L=1500 mm）是短柱算例，演示屈服控制；`example/cantilever-ipe.json`（K=2）演示约束系数加倍对 Pcr 的影响。

## 关键约定

- 全部公式使用自然单位体系：长度 mm、应力 MPa、力 N（报表中 ≥1 MN 的量以 kN 显示）。
- 欧拉临界载荷 Pcr=π²EI/(KL)²，分母是有效长度 KL 的平方：只把 L 加倍或只把 K 从 1 改到 2，Pcr 都变为 1/4；只把 I 加倍，Pcr 加倍。
- Perry 缺陷 η=a(λ−λ0) 只在长柱区（λ>λ0）生效；折减应力 σPR=0.5(fy+(1+η)σe)−√(0.25(fy+(1+η)σe)²−fy·σe) 恒不超过 min(fy, σe)，因此短柱永不出现"欧拉超屈服"的结果。
- 控制模式三选一：`yield`（短柱，材料屈服控制）、`euler`（长柱无缺陷，等于欧拉）、`perry`（长柱带缺陷，折减）。
- 第 n 阶欧拉载荷 Pn=n²·Pcr：二阶为 4 倍一阶、三阶为 9 倍一阶；半波长度 KL/n。
- Johnson 抛物线在中间柱区（λ<λ0√2）低于欧拉，并在过渡点 λc=λ0√2 与欧拉相接，该点应力为 fy/2；更细长时退回欧拉。无量纲长细比 λ̄=λ/λ0 上的 χ 折减：λ̄≤0.2 时 χ=1，且 χ 不超过欧拉上限 1/λ̄²。
- `check` 子命令对 L 加倍、K 加倍、I 加倍、a=0、二阶模态、Johnson 过渡连续六条规则逐一自查并打印 PASS/FAIL。
- `design` 子命令反求惯性矩采用二分迭代，上限 64 次；目标载荷达到或超过屈服承载力上限 fy·A 时判定不可行，迭代不收敛时报错。

## 失败行为

文件不存在、JSON 非法、字段缺失、未知字段、L≤0、I≤0、E≤0、K≤0、a<0、长细比 λ=0、设计迭代不收敛、目标载荷不可行——一律向 stderr 输出带 `euler-col:` 前缀的错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . buck example/pinned-ipe.json
```

## 目录

- `internal/column/` — 算例模型、JSON 解析、物理校验、几何量（r、λ、λ0）与派生副本
- `internal/strength/` — Euler 临界载荷、Perry 折减、控制模式、交叉规则与反问题迭代
- `internal/report/` — 报表渲染、交叉规则报告、设计报告与帮助文本
- `example/` — 离线小算例
