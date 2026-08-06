package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// 给每行文本加前缀和/或后缀，num 为真时每行前面带上从 1 开始的行号
func applyPrefix(lines []string, pre, suf string, num bool) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		line := pre + l + suf
		if num {
			line = fmt.Sprintf("%d\t%s", i+1, line)
		}
		out[i] = line
	}
	return out
}

func main() {
	pre := flag.String("p", "", "前缀")
	suf := flag.String("s", "", "后缀")
	num := flag.Bool("num", false, "每行前面加行号")
	rename := flag.Bool("rename", false, "对给出的文件加前缀/后缀改名（而不是处理文本内容）")
	flag.Parse()

	if *rename {
		renameFiles(flag.Args(), *pre, *suf)
		return
	}

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	for _, l := range applyPrefix(lines, *pre, *suf, *num) {
		fmt.Println(l)
	}
}

// renameFiles 给一批文件加上前缀/后缀后重命名
// 比如 go-prefix -p bak_ -rename a.txt b.txt 会得到 bak_a.txt / bak_b.txt
func renameFiles(paths []string, pre, suf string) {
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "rename 模式需要给出文件名")
		os.Exit(2)
	}
	for _, p := range paths {
		dir := filepath.Dir(p)
		base := filepath.Base(p)
		newName := filepath.Join(dir, pre+base+suf)
		if err := os.Rename(p, newName); err != nil {
			fmt.Printf("%s -> 改名失败: %v\n", p, err)
			continue
		}
		fmt.Printf("%s -> %s\n", p, newName)
	}
}
