package main

import "strings"

// merge3 做三路合并。base 是共同祖先，ours/theirs 是两边改动。
// 返回合并结果和是否有冲突。冲突处用标记包起来。
func merge3(base, ours, theirs string) (string, bool) {
	bl := splitLines(base)
	ol := splitLines(ours)
	tl := splitLines(theirs)

	max := len(bl)
	if len(ol) > max {
		max = len(ol)
	}
	if len(tl) > max {
		max = len(tl)
	}

	var sb strings.Builder
	conflict := false
	for i := 0; i < max; i++ {
		b := lineAt(bl, i)
		o := lineAt(ol, i)
		t := lineAt(tl, i)

		switch {
		case o == t:
			// 两边一样（含都删了），直接用
			if o != "" {
				sb.WriteString(o + "\n")
			}
		case o == b:
			// 我们没动，用他们的
			if t != "" {
				sb.WriteString(t + "\n")
			}
		case t == b:
			// 他们没动，用我们的
			if o != "" {
				sb.WriteString(o + "\n")
			}
		default:
			// 两边都改了且不同 -> 冲突
			conflict = true
			sb.WriteString("<<<<<<< ours\n")
			if o != "" {
				sb.WriteString(o + "\n")
			}
			sb.WriteString("=======\n")
			if t != "" {
				sb.WriteString(t + "\n")
			}
			sb.WriteString(">>>>>>> theirs\n")
		}
	}
	return sb.String(), conflict
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return ""
}
