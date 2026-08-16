# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一次合并把策略文件写成了两段：文件里先是一个完整的 JSON 对象，紧接着又跟了第二个对象。mineguard 一声不响就加载成功了，跑出来的报告用的是第一段里的阈值，第二段那些改动完全没生效，我们盯着文件里明明写着的新阈值查了半天才发现是这个。同样的写法在别的地方也一样：对象后面跟数组、跟一个数字、跟 null，甚至连着三个对象，全都能通过。改错成员名（比如把 gas 写成 gass）会被明确拒绝，唯独多出来的这一整段没有任何提示。我们靠“加载不过就报错”来保证线上跑的策略和文件一致，现在这条保证是空的。请修复解码对多余顶层值的处理，同时保持空文档被拒绝、未知成员被拒绝、BOM 被剥掉、JSON Lines 逐行解码与行号、编码时的固定缩进和不转义 HTML 等既有行为不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-83
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-83.git
- parent SHA：683bf5af98582cfeab93024b18a2a12bcaea3bea

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-83.git bug-repro
cd bug-repro
git checkout --detach 683bf5af98582cfeab93024b18a2a12bcaea3bea
go test ./internal/strictjson -run "^TestDecodeRefusesASecondTopLevelValue$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/strictjson -run "^TestDecodeRefusesASecondTopLevelValue$" -count=1 -v
=== RUN   TestDecodeRefusesASecondTopLevelValue
    trailing_test.go:32: two objects: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: two objects on lines: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: object then array: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: object then scalar: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: object then null: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: three objects: a document with a second top-level value must be refused, decoded {Label:a Decimals:0}
--- FAIL: TestDecodeRefusesASecondTopLevelValue (0.00s)
FAIL
FAIL	MineGuard/internal/strictjson	0.002s
FAIL

```

stderr：

```text
warning: internal/strictjson/trailing_test.go has type 100755, expected 100644
warning: internal/strictjson/trailing_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/strictjson -run "^TestDecodeRefusesASecondTopLevelValue$" -count=1 -v
=== RUN   TestDecodeRefusesASecondTopLevelValue
    trailing_test.go:32: object then scalar: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: object then null: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: three objects: a document with a second top-level value must be refused, decoded {Label:a Decimals:0}
    trailing_test.go:32: two objects: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: two objects on lines: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
    trailing_test.go:32: object then array: a document with a second top-level value must be refused, decoded {Label:first Decimals:0}
--- FAIL: TestDecodeRefusesASecondTopLevelValue (0.03s)
FAIL
FAIL	MineGuard/internal/strictjson	0.194s
FAIL

```

stderr：

```text
warning: internal/strictjson/trailing_test.go has type 100755, expected 100644
warning: internal/strictjson/trailing_test.go has type 100755, expected 100644

```

## 通过条件

对象后紧跟另一个对象、跟数组、跟标量、跟 null 以及连续三个对象等文档在 Decode 与 DecodeFile 上都返回错误，错误文本指明多出的顶层值，DecodeFile 的错误里带上文件名；单个对象前后带空格、带尾随换行、带多个尾随空行仍能正常解码且取值正确；空文档与未知成员仍被拒绝、BOM 仍被剥掉、DecodeLines 的空行跳过与物理行号、Encode/EncodeCompact 的输出形态等既有行为不回归；定向测试、全量 go test ./... -count=1 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
