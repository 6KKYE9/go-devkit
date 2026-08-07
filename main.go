package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		return
	}
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "token":
		// devkit token [字节数]，默认 16 字节
		n := 16
		if len(rest) > 0 {
			fmt.Sscanf(rest[0], "%d", &n)
		}
		tok, err := genToken(n)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Println(tok)
	case "wrap":
		// 从管道读，按宽度折行
		width := 40
		if len(rest) > 0 {
			fmt.Sscanf(rest[0], "%d", &width)
		}
		text := readPipe()
		fmt.Println(wrapText(text, width))
	case "freq":
		// 词频统计，从管道读
		text := readPipe()
		for _, p := range wordFreq(text) {
			fmt.Printf("%d\t%s\n", p.Count, p.Word)
		}
	case "ring":
		// 一致性哈希演示：devkit ring node1 node2 key
		if len(rest) < 3 {
			fmt.Println("用法: devkit ring <节点...> <要定位的key>")
			return
		}
		r := newHashRing()
		for _, n := range rest[:len(rest)-1] {
			r.Add(n)
		}
		fmt.Println("命中节点:", r.Get(rest[len(rest)-1]))
	case "complex":
		// devkit complex a b c d  -> (a+bi)*(c+di)
		if len(rest) < 4 {
			fmt.Println("用法: devkit complex <re1> <im1> <re2> <im2>")
			return
		}
		var nums [4]float64
		for i := 0; i < 4; i++ {
			fmt.Sscanf(rest[i], "%f", &nums[i])
		}
		x := Complex{nums[0], nums[1]}
		y := Complex{nums[2], nums[3]}
		fmt.Printf("%s * %s = %s\n", x, y, x.Mul(y))
	case "fact":
		var n int64
		if len(rest) > 0 {
			fmt.Sscanf(rest[0], "%d", &n)
		}
		res, err := factorial(n)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Println(res.String())
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Println("不认识子命令:", cmd)
		usage()
	}
}

func readPipe() string {
	scanner := bufio.NewScanner(os.Stdin)
	var b strings.Builder
	for scanner.Scan() {
		b.WriteString(scanner.Text())
		b.WriteString("\n")
	}
	return b.String()
}

func usage() {
	fmt.Println("go-devkit 开发者杂货铺，一个二进制带一堆小工具")
	fmt.Println("子命令:")
	fmt.Println("  token [字节]        生成随机 hex token，默认 16 字节")
	fmt.Println("  wrap [宽度]         从管道读文本，按宽度折行（默认 40）")
	fmt.Println("  freq                从管道读文本，统计词频")
	fmt.Println("  ring <节点...> <key>  一致性哈希定位演示")
	fmt.Println("  complex a b c d     复数 (a+bi)*(c+di)")
	fmt.Println("  fact <n>            大整数阶乘")
}
