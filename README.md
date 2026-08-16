# diffmerge

两个小功能，纯标准库：

**diff**：两个文件逐行比对，输出统一 diff（`-` 删除、`+` 新增、空格相同），基于 LCS 对齐。

```bash
diffmerge diff a.txt b.txt
```

**merge**：三路合并，给共同祖先、我们的、他们的三个版本，按行合并。

```bash
diffmerge merge base.txt ours.txt theirs.txt
```

合并规则：两边一样直接留；只有一边动了就采用那边的；两边都改了同一行就标冲突（`<<<<<<< ours` / `>>>>>>> theirs`），并以非零退出。

注意：这是**按行号对齐**的简化合并，不是基于语法树的精确合并。插入/删除导致行偏移时可能误报冲突——日常小文件够用，大改动还是交给 `git merge`。

## License

MIT
