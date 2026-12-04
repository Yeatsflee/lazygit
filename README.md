# Lazygit 自定义版本下载

这里保存已验证的可执行发行包，方便在新机器上安装。
源码位于 [`no-custom-patch-on-enter`](https://github.com/Yeatsflee/lazygit/tree/no-custom-patch-on-enter) 分支。

| 版本 | 平台 | 下载 | 校验 |
| --- | --- | --- | --- |
| `cffa4a06` | Linux x86_64 / amd64（静态链接） | [发行包](https://raw.githubusercontent.com/Yeatsflee/lazygit/binaries/linux-amd64/cffa4a06/lazygit-cffa4a06-linux-amd64.tar.gz) | [SHA256SUMS](https://raw.githubusercontent.com/Yeatsflee/lazygit/binaries/linux-amd64/cffa4a06/SHA256SUMS) |
| `24c3b7da` | Linux x86_64 / amd64（静态链接） | [发行包](https://raw.githubusercontent.com/Yeatsflee/lazygit/binaries/linux-amd64/24c3b7da/lazygit-24c3b7da-linux-amd64.tar.gz) | [SHA256SUMS](https://raw.githubusercontent.com/Yeatsflee/lazygit/binaries/linux-amd64/24c3b7da/SHA256SUMS) |

## 在新机器上安装

确认 `uname -sm` 输出为 `Linux x86_64`。在 Bash 中执行：

```bash
(
  set -eu
  download_dir=$(mktemp -d)
  cd "$download_dir"
  download_url=https://raw.githubusercontent.com/Yeatsflee/lazygit/binaries/linux-amd64/cffa4a06
  curl -fL "$download_url/lazygit-cffa4a06-linux-amd64.tar.gz" -o lazygit-cffa4a06-linux-amd64.tar.gz
  curl -fL "$download_url/SHA256SUMS" -o SHA256SUMS
  sha256sum -c SHA256SUMS
  tar -xzf lazygit-cffa4a06-linux-amd64.tar.gz
  mkdir -p "$HOME/.local/bin"
  install -m 755 lazygit "$HOME/.local/bin/.lazygit-cffa4a06.new"
  mv -f "$HOME/.local/bin/.lazygit-cffa4a06.new" "$HOME/.local/bin/lazygit"
  "$HOME/.local/bin/lazygit" --version
)
```

如果机器上已安装其他版本，请先备份原来的可执行文件。
预期版本为 `cffa4a06`，完整源码提交为 `cffa4a06fb09b491f06198e09fa5707df27a555c`。
macOS 和 ARM 需要对应平台的构建，不能使用此包。

把 `~/.local/bin` 放在 `PATH` 前面。左右对比还需安装 Delta，并合并 [发布说明中的 diff 配置](linux-amd64/cffa4a06/RELEASE_NOTES.md)。

## 已包含的自定义功能

- 在 2 区选文件或 4 区选提交，按 `0` 进入 diff 区，再按 `s` 来回切换 unified 与左右对比。

- 在 2、4 区，`o` 与 Enter 一样进入文件或目录。
- 在 0、2、4 区浏览时：`p` 返回父级，`Ctrl-O` / `Ctrl-I` 后退和前进，`Ctrl-U` / `Ctrl-D` 翻半页，`gg` / `G` 跳到顶部和底部。
- `Ctrl-I` 和 Tab 在这些浏览区域使用相同的前进操作。
- 在 2 区文件目录树和 4 区进入本地提交后的文件目录树：`za` 切换折叠，`zc` / `zo` 折叠和展开当前目录，`zM` / `zR` 全部折叠和展开。
- 这两处目录树中，`zz` 调用原来的 `z` 操作（默认是撤销）。平铺列表及其他区域保留单个 `z` 的原行为。

个人布局和配置不包含在发行包内。如需与旧机器完全一致，请另行同步自己的 `~/.config/lazygit/config.yml`。
`lg` 是 shell 别名；新机器可在 shell 配置中添加 `alias lg='lazygit'`。

发行包包含原项目的 LICENSE。构建说明见版本目录内的 `RELEASE_NOTES.md`。
