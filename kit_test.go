package main

import (
	"strings"
	"testing"
)

func TestGenToken(t *testing.T) {
	tok, err := genToken(16)
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 32 {
		t.Errorf("16 字节应出 32 位 hex, 得到 %d", len(tok))
	}
	if _, err := genToken(0); err == nil {
		t.Error("0 字节应报错")
	}
}

func TestWrapText(t *testing.T) {
	// 宽度 1 时每个词都得自己一行，绝不该出现 "a b" 连写
	if strings.Contains(wrapText("a b c d e", 1), "a b") {
		t.Error("窄宽度不应把多个词挤一行")
	}
	// 宽度够时整段一行
	if wrapText("a b c", 100) != "a b c" {
		t.Errorf("足够宽度应整段一行, 得到 %q", wrapText("a b c", 100))
	}
}

func TestWordFreq(t *testing.T) {
	freq := wordFreq("Go Go 你 你 你")
	// 你 出现 3 次应排第一
	if freq[0].Word != "你" || freq[0].Count != 3 {
		t.Errorf("词频排序不对: %v", freq[:1])
	}
}

func TestHashRing(t *testing.T) {
	r := newHashRing()
	r.Add("n1")
	r.Add("n2")
	r.Add("n3")
	// 同一个 key 多次取应稳定
	if r.Get("user:1") != r.Get("user:1") {
		t.Error("哈希环应稳定")
	}
	// 加了节点后，任意 key（含空串）都应落到某个节点上
	if r.Get("") == "" {
		t.Error("有节点时空 key 也应命中某个节点")
	}
}

func TestComplex(t *testing.T) {
	x := Complex{1, 2}
	y := Complex{3, 4}
	// (1+2i)(3+4i) = -5 + 10i
	z := x.Mul(y)
	if z.Re != -5 || z.Im != 10 {
		t.Errorf("复数乘法不对: %s", z)
	}
}

func TestFactorial(t *testing.T) {
	f, err := factorial(5)
	if err != nil {
		t.Fatal(err)
	}
	if f.String() != "120" {
		t.Errorf("5! 应为 120, 得到 %s", f.String())
	}
	if _, err := factorial(-1); err == nil {
		t.Error("负数阶乘应报错")
	}
}
