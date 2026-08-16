package main

import (
	"strings"
)

// diffLine 是 diff 的一行。
type diffLine struct {
	kind int // 0 相同, 1 删除(-), 2 新增(+)
	text string
}

// diff 做两文本的最长公共子序列（LCS）对齐，返回逐行 diff。
func diff(a, b string) []diffLine {
	al := splitLines(a)
	bl := splitLines(b)
	n, m := len(al), len(bl)
	// dp[i][j] = LCS 长度
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if al[i] == bl[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []diffLine
	i, j := 0, 0
	for i < n && j < m {
		if al[i] == bl[j] {
			out = append(out, diffLine{0, al[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			out = append(out, diffLine{1, al[i]})
			i++
		} else {
			out = append(out, diffLine{2, bl[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, diffLine{1, al[i]})
	}
	for ; j < m; j++ {
		out = append(out, diffLine{2, bl[j]})
	}
	return out
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// formatDiff 渲染成统一 diff 文本。
func formatDiff(d []diffLine) string {
	var sb strings.Builder
	for _, l := range d {
		switch l.kind {
		case 1:
			sb.WriteString("- " + l.text + "\n")
		case 2:
			sb.WriteString("+ " + l.text + "\n")
		default:
			sb.WriteString("  " + l.text + "\n")
		}
	}
	return sb.String()
}
