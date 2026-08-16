package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法:")
		fmt.Println("  diffmerge diff 文件A 文件B        # 打印统一 diff")
		fmt.Println("  diffmerge merge 祖先 我们 他们    # 三路合并")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "diff":
		if len(os.Args) < 4 {
			fmt.Println("diff 需要两个文件")
			os.Exit(2)
		}
		a, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		b, err := os.ReadFile(os.Args[3])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(formatDiff(diff(string(a), string(b))))
	case "merge":
		if len(os.Args) < 5 {
			fmt.Println("merge 需要三个文件: 祖先 我们 他们")
			os.Exit(2)
		}
		base, _ := os.ReadFile(os.Args[2])
		ours, _ := os.ReadFile(os.Args[3])
		theirs, _ := os.ReadFile(os.Args[4])
		out, conflict := merge3(string(base), string(ours), string(theirs))
		fmt.Print(out)
		if conflict {
			fmt.Fprintln(os.Stderr, "有冲突，请手动解决 <<<<<<< 标记")
			os.Exit(1)
		}
	default:
		fmt.Printf("未知命令 %q\n", os.Args[1])
		os.Exit(2)
	}
}
