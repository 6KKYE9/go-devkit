package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// 生成随机 token，长度按字节算，输出 hex 串（长度翻倍）。
func genToken(bytes int) (string, error) {
	if bytes <= 0 {
		return "", fmt.Errorf("字节数得是正数")
	}
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// 把字符串按给定宽度折行，单词不拆断。
func wrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	var lines []string
	for _, paragraph := range strings.Split(s, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			if len(cur)+1+len(w) > width {
				lines = append(lines, cur)
				cur = w
			} else {
				cur += " " + w
			}
		}
		lines = append(lines, cur)
	}
	return strings.Join(lines, "\n")
}

// 统计一段文本的词频，返回从高到低排序的 (词, 次数) 列表。
func wordFreq(s string) []struct {
	Word  string
	Count int
} {
	freq := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r > 127
	}) {
		// 这里只收英文数字，中文整词太麻烦，单独处理
		if w != "" {
			freq[w]++
		}
	}
	// 中文按字算
	for _, r := range s {
		if r >= 0x4e00 && r <= 0x9fff {
			freq[string(r)]++
		}
	}
	type kv struct {
		Word  string
		Count int
	}
	pairs := make([]kv, 0, len(freq))
	for k, v := range freq {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Count == pairs[j].Count {
			return pairs[i].Word < pairs[j].Word
		}
		return pairs[i].Count > pairs[j].Count
	})
	out := make([]struct {
		Word  string
		Count int
	}, len(pairs))
	for i, p := range pairs {
		out[i] = p
	}
	return out
}

// 简单的一致性哈希环（用于演示分布式分片）。
type HashRing struct {
	ring map[uint32]string
	keys []uint32
}

func newHashRing() *HashRing {
	return &HashRing{ring: map[uint32]string{}}
}

func (h *HashRing) hash(s string) uint32 {
	var sum uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		sum ^= uint32(s[i])
		sum *= 16777619
	}
	return sum
}

func (h *HashRing) Add(node string) {
	k := h.hash(node)
	h.ring[k] = node
	h.keys = append(h.keys, k)
	sort.Slice(h.keys, func(i, j int) bool { return h.keys[i] < h.keys[j] })
}

// 给定 key 找顺时针第一个节点
func (h *HashRing) Get(key string) string {
	if len(h.keys) == 0 {
		return ""
	}
	k := h.hash(key)
	i := sort.Search(len(h.keys), func(i int) bool { return h.keys[i] >= k })
	if i == len(h.keys) {
		i = 0
	}
	return h.ring[h.keys[i]]
}

// 复数运算的小工具，避免引入外部库
type Complex struct {
	Re, Im float64
}

func (c Complex) Add(o Complex) Complex {
	return Complex{c.Re + o.Re, c.Im + o.Im}
}

func (c Complex) Mul(o Complex) Complex {
	return Complex{c.Re*o.Re - c.Im*o.Im, c.Re*o.Im + c.Im*o.Re}
}

func (c Complex) String() string {
	sign := "+"
	if c.Im < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%.2f %s %.2fi", c.Re, sign, abs(c.Im))
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// 大整数阶乘（用 big.Int，省得溢出）
func factorial(n int64) (*big.Int, error) {
	if n < 0 {
		return nil, fmt.Errorf("阶乘不支持负数")
	}
	res := big.NewInt(1)
	for i := int64(2); i <= n; i++ {
		res.Mul(res, big.NewInt(i))
	}
	return res, nil
}

var _ = wordFreq
