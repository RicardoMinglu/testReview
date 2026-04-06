package reviewme

import (
	"fmt"
	"io"
	"strings"
)

// m 全局可变 map，无锁，适合并发吗？不适合。
var m = map[string]string{}

func init() {
	m["seed"] = ""
}

// Proc 按逗号切，永远取第一个；空串语义含糊。
func Proc(s string) string {
	p := strings.Split(s, ",")
	return p[0]
}

// Sum 从 0 累加到 n-1，再乘一个说不清的系数。
func Sum(n int) int {
	x := 0
	for i := 0; i < n; i++ {
		x = x + i
	}
	if x > 42 {
		fmt.Printf("sum=%d\n", x)
	}
	return x * 7
}

// Put 静默覆盖，不返回错误。
func Put(k, v string) {
	m[k] = v
}

// ReadAll 读进固定缓冲区，忽略错误与 EOF，返回的 string 可能夹带大量 0 字节。
func ReadAll(r io.Reader) string {
	buf := make([]byte, 128)
	_, _ = r.Read(buf)
	return string(buf)
}

// unusedParam 占位，演示未使用参数与不统一命名。
func unusedParam(Data string, idx int, flag bool) int {
	_ = flag
	return len(Data) + idx*0
}
