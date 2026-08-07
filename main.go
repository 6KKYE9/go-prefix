package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 给每行文本加前缀和/或后缀，num 为真时每行前面带上从 1 开始的行号
// pad>0 时行号补零到 pad 位宽（如 pad=3 得到 001）
func applyPrefix(lines []string, pre, suf string, num bool, pad int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		line := pre + l + suf
		if num {
			n := i + 1
			if pad > 0 {
				line = fmt.Sprintf("%0*d\t%s", pad, n, line)
			} else {
				line = fmt.Sprintf("%d\t%s", n, line)
			}
		}
		out[i] = line
	}
	return out
}

func main() {
	pre := flag.String("p", "", "前缀")
	suf := flag.String("s", "", "后缀")
	num := flag.Bool("num", false, "每行前面加行号")
	pad := flag.Int("pad", 0, "行号补零到几位宽，比如 -pad 3 得到 001；只和 -num 一起用")
	rename := flag.Bool("rename", false, "对给出的文件加前缀/后缀改名（而不是处理文本内容）")
	dry := flag.Bool("dry", false, "rename 模式下只预览要改成的名字，不真改")
	outPath := flag.String("o", "", "结果写到这个文件，不给就打到标准输出")
	flag.Parse()

	if *rename {
		renameFiles(flag.Args(), *pre, *suf, *dry)
		return
	}

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	out := applyPrefix(lines, *pre, *suf, *num, *pad)
	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(strings.Join(out, "\n")+"\n"), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s\n", *outPath)
		return
	}
	for _, l := range out {
		fmt.Println(l)
	}
}

// renameFiles 给一批文件加上前缀/后缀后重命名
// 比如 go-prefix -p bak_ -rename a.txt b.txt 会得到 bak_a.txt / bak_b.txt
// dry 为真时只打印将要改成的名字，不真正执行改名
func renameFiles(paths []string, pre, suf string, dry bool) {
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "rename 模式需要给出文件名")
		os.Exit(2)
	}
	for _, p := range paths {
		dir := filepath.Dir(p)
		base := filepath.Base(p)
		newName := filepath.Join(dir, pre+base+suf)
		if dry {
			fmt.Printf("%s -> %s\n", p, newName)
			continue
		}
		if err := os.Rename(p, newName); err != nil {
			fmt.Printf("%s -> 改名失败: %v\n", p, err)
			continue
		}
		fmt.Printf("%s -> %s\n", p, newName)
	}
}
