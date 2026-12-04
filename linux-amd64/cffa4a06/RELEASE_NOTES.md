# Lazygit 自定义版 cffa4a06（Linux amd64）

工作区文件和提交的普通 diff 区都支持 `s` 切换显示方式。

- [源码提交（cffa4a06）](https://github.com/Yeatsflee/lazygit/commit/cffa4a06fb09b491f06198e09fa5707df27a555c)
- 构建工具链为 Go 1.25.0，源码提交时间为 `2026-12-04T08:33:21Z`。
- 可执行文件 SHA256 为 `557dcc674a0c4ef930a0d7635eae6f911b2e18ead79c5c7a1929d4b71c681867`。
- 发行包包含 `lazygit`、MIT `LICENSE` 和附有配置示例的 `README.md`。

## 在 diff 区切换显示方式

在文件列表（2 区）或提交列表（4 区）选中目标，按 `0` 进入 diff 区，再按 `s` 在 unified 与左右对比之间切换。左右视图使用 Delta，已用 `delta 0.19.1` 验证。运行 `delta --version` 可检查安装情况。

在 `~/.config/lazygit/config.yml` 中配置以下 `git.pagers`。文件已有 `git:` 时，把 `pagers:` 合并到该段。左边显示旧代码，右边显示新代码，文件名和分隔线使用浅蓝色，红绿采用 Delta 默认配色。

```yaml
git:
  pagers:
    - {}
    - pager: >-
        delta --side-by-side --paging=never
        --file-style=111 --file-decoration-style='111 ul'
        --hunk-header-style=omit
        --line-numbers-left-style=111 --line-numbers-right-style=111 --inline-hint-style=111
```

## 从源码复现可执行文件

在源码提交 `cffa4a06fb09b491f06198e09fa5707df27a555c` 的仓库根目录运行以下命令，然后比对上面的可执行文件 SHA256。

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local \
  go build -mod=vendor -trimpath -buildvcs=false \
    -ldflags='-s -w -X main.version=cffa4a06 -X main.commit=cffa4a06fb09b491f06198e09fa5707df27a555c -X main.date=2026-12-04T08:33:21Z -X main.buildSource=source' -o /tmp/lazygit-cffa4a06 .
sha256sum /tmp/lazygit-cffa4a06
```
