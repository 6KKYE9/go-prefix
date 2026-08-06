package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

// 给每行文本加前缀和/或后缀
func applyPrefix(lines []string, pre, suf string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = pre + l + suf
	}
	return out
}

func main() {
	pre := flag.String("p", "", "前缀")
	suf := flag.String("s", "", "后缀")
	flag.Parse()

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	for _, l := range applyPrefix(lines, *pre, *suf) {
		fmt.Println(l)
	}
}
