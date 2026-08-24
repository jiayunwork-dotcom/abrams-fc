# abrams-fc

abrams-fc 是一个混凝土水灰比–抗压强度核算命令行工具。它从 JSON 算例读取水灰比（w/c）、水泥强度等级与龄期，用 Abrams 或 Bolomey 公式计算 28 天抗压强度，再用 ACI 式龄期曲线折算到指定龄期，输出 f_c、龄期系数以及是否达到设计标号。

能力边界：本工具只做水灰比–强度和龄期发展这两块混凝土强度内核；不做配合比的完整优化，也不涉及生产调度或物流环节。

## 物理模型

### 28 天强度

Abrams 公式：

    f_c = A / B^(w/c)

其中 A、B 按水泥强度等级钉死（32.5 / 42.5 / 52.5 各一套标定）。

Bolomey 公式：

    f_c = K (c/w − κ)

其中 c/w 为灰水比（w/c 的倒数），K、κ 同样按水泥等级标定。

### 龄期发展

ACI 式龄期曲线：

    f(t) = f_28 · t / (a + b·t)

常数 a、b 按水泥等级标定，并满足 a + 28b = 28，因此 28 天龄期系数恰为 1，7 天强度必然低于 28 天强度。

## 用法

```text
abrams-fc strength example/c30-0p5.json
```

输出示例（数值来自求解内核）：

```text
Abrams water-cement strength check
----------------------------------------
cement grade : P.O 32.5
model        : abrams
w/c          : 0.50
age          : 28.0 d
age factor   : 1.000
f_c28        : 34.90 MPa
f_c(t)       : 34.90 MPa
design grade : C30 (30.0 MPa)
result       : MEETS design grade 30.0 MPa
```

### 子命令

| 子命令 | 作用 |
|--------|------|
| `strength <file.json>` | 按算例核算强度并判断是否达标 |
| `design <file.json> [--target M]` | 反解达到目标 28 天强度所需的水灰比 |
| `sweep <file.json>` | 列出当前水泥等级在 w/c 0.40–0.80 上的 28 天强度 |
| `maturity <file.json>` | 列出当前水泥等级 3/7/14/21/28/56 天的龄期系数 |
| `compare [--wc 0.5] [--model abrams]` | 在同一水灰比下列出三个水泥等级 |
| `verify <file.json>` | 复核内核的交叉一致性规则 |
| `version` / `help` | 版本与帮助 |

## 算例 JSON

`example/c30-0p5.json`：

```json
{
  "waterCementRatio": 0.5,
  "cementGrade": "32.5",
  "ageDays": 28,
  "designGradeMpa": 30,
  "model": "abrams"
}
```

字段说明：

- `waterCementRatio`：水灰比，必须满足 0 < w/c ≤ 1.2。
- `cementGrade`：水泥强度等级，支持 32.5、42.5、52.5（也容忍 "P.O 42.5"、"32.5R" 这类写法）。
- `ageDays`：龄期（天），必须为正。
- `designGradeMpa`：设计标号（MPa），缺省为 30。
- `model`：强度公式，`abrams`（缺省）或 `bolomey`。

非法输入会在标准错误输出原因并以非零退出码结束，例如水灰比为 0、水灰比超过 1.2、龄期为负、水泥等级为空或未知，都会给出明确报错。

## 交叉一致性

工具内置并始终满足以下三条规则，`verify` 子命令可随时复核：

1. 只把 w/c 从 0.4 加到 0.6，强度下降；
2. 只把龄期从 7 天加到 28 天，强度上升；
3. 只把水泥等级从 32.5 换到 52.5，同一水灰比下强度升高。

## 构建与测试

```text
go build ./...
go test ./...
```

需要 Go 1.21+，纯标准库，无第三方依赖。

## 许可

MIT，见 LICENSE。
