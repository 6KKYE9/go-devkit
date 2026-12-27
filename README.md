# go-devkit

想随手算个复数、求个阶乘、看看哈希环分片落哪，犯不着为这几秒的事开个大工程。

## 子命令

```bash
go run . token 16            # 生成 16 字节随机 hex token
go run . wrap 30             # 从管道读文本，按 30 宽折行
echo "a a b 你 你 你" | go run . freq   # 词频从高到低
go run . ring n1 n2 n3 user:1            # 一致性哈希定位演示
go run . complex 1 2 3 4    # (1+2i)*(3+4i)
go run . fact 20            # 20 的阶乘（用 big.Int，不会溢出）
```

凑手用的，不是每个都做到工业级。哈希环用 FNV 简单散列演示分片思路，复数/阶乘也就是个计算器。需要正经能力另找专门库。
