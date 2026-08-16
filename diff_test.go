package main

import (
	"strings"
	"testing"
)

func TestDiff(t *testing.T) {
	a := "a\nb\nc\n"
	b := "a\nx\nc\n"
	d := diff(a, b)
	out := formatDiff(d)
	if !strings.Contains(out, "- b") {
		t.Fatal("应标记删除 b")
	}
	if !strings.Contains(out, "+ x") {
		t.Fatal("应标记新增 x")
	}
	if !strings.Contains(out, "  a") {
		t.Fatal("相同行应保留")
	}
}

func TestMergeNoConflict(t *testing.T) {
	// 我们在第 2 行改，他们没动 -> 用我们的
	base := "1\n2\n3\n"
	ours := "1\nTWO\n3\n"
	theirs := "1\n2\n3\n"
	out, conflict := merge3(base, ours, theirs)
	if conflict {
		t.Fatal("不该有冲突")
	}
	if !strings.Contains(out, "TWO") {
		t.Fatal("合并结果该有我们的改动")
	}
}

func TestMergeConflict(t *testing.T) {
	base := "1\n2\n3\n"
	ours := "1\nTWO\n3\n"
	theirs := "1\nZWEI\n3\n"
	out, conflict := merge3(base, ours, theirs)
	if !conflict {
		t.Fatal("两边都改同一行应冲突")
	}
	if !strings.Contains(out, "<<<<<<< ours") || !strings.Contains(out, ">>>>>>> theirs") {
		t.Fatal("冲突标记要有")
	}
}

func TestSplitLines(t *testing.T) {
	if got := splitLines(""); got != nil {
		t.Fatal("空串应返回 nil")
	}
	if len(splitLines("a\r\nb")) != 2 {
		t.Fatal("CRLF 应被归一化")
	}
}
