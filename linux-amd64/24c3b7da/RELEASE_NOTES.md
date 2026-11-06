# Lazygit 自定义版 24c3b7da（Linux amd64）

这是已经在本机、186 和 omni 验证使用的同一份静态链接可执行文件。

- 源码提交：`24c3b7da630a205574359f5109a3658f46798f01`
- 构建时间：`2026-10-27T08:36:35Z`
- 平台：Linux x86_64 / amd64
- 内容：`lazygit`、MIT `LICENSE`、安装与快捷键说明 `README.md`
- 运行时需要 Git，无需 Go 工具链或重新编译。

自定义功能包括 0、2、4 区的 `gg/G`、`Ctrl-U/D`、浏览历史 `Ctrl-O/I`，以及 2 区和 4 区文件目录树的 `za`、`zc/zo`、`zM/zR`。
文件树中 `zz` 保留原来的 `z` 操作，平铺模式与其他区域保留单键 `z`。
多数终端将 `Ctrl-I` 与 Tab 视为同一个键，因此这两个键在浏览上下文中都用于历史前进。

下载压缩包和 `SHA256SUMS` 后先运行 `sha256sum -c SHA256SUMS`，解压后按包内 `README.md` 安装。
本包不包含用户配置；需要相同布局时，另行复制现有 Lazygit 配置。

可执行文件 SHA256：

```text
246b8694753ce0979f1d51c57f7eb40ec90b5c7bd9cd2f36dd4cee93a01f73c3
```
