# MyMD

基于 [ArcMD](https://github.com/Ciao1019/ArcMD)（MIT License）核心排版引擎抽取的轻量级、Typora 风格 macOS 原生多标签 Markdown 编辑器。采用纯 Go + [MyGo](https://github.com/egoist/mygo)（`CGO_ENABLED=0`）构建，去掉了多空间、知识库、AI、插件、数据库和白板等重型模块，专注于随时秒开、编辑和导出任意本地 `.md` 文件。

## 核心特性

- **Typora 风格所见即所得**：保留 ArcMD 原生引擎的实时排版、标题折叠、代码块高亮、表格、斜杠命令菜单、查找替换与字数统计。
- **单窗多标签**：顶部极简标签栏支持多文档并行编辑、未保存圆点提示、一键新建与关闭确认。
- **随时打开任意 `.md` 文件**：支持 `⌘O` 选择文件、直接拖放 `.md` 到窗口、命令行传参、双击或右键「打开方式」关联。
- **保留进阶渲染与导出**：内置 KaTeX 数学公式（行内与块级）、Mermaid 流程图/时序图渲染，以及纯 Go 矢量 PDF 导出（`⇧⌘E`，含大纲书签）。
- **源码模式与大纲侧栏**：随时 `⇧⌘M` 切换等宽 Markdown 源码模式；左侧可折叠侧边栏（`⌘\`）支持实时标题大纲跳转、同目录 `.md` 文件列表与最近打开记录。
- **极简明暗外观**：自动跟随系统或手动切换浅色/深色主题（`⇧⌘D`），无轮询定时器，低 CPU 与低内存占用。

## 常用快捷键

| 快捷键 | 功能 |
| --- | --- |
| `⌘T` / `⌘N` | 新建标签页 |
| `⌘O` | 打开本地 Markdown 文件 |
| `⌘S` / `⇧⌘S` | 保存 / 另存为 |
| `⌘W` | 关闭当前标签页 |
| `⌘1`–`⌘9` / `⌃Tab` | 切换标签页 |
| `⌘\` | 显示/隐藏左侧边栏（大纲 / 文件） |
| `⇧⌘M` | 切换所见即所得 / 源码模式 |
| `⇧⌘E` | 导出矢量 PDF |
| `⇧⌘D` | 切换浅色 / 深色外观 |
| `⌘=` / `⌘-` / `⌘0` | 放大 / 缩小 / 重置缩放 |

## 本地运行、安装与发版

```bash
# 查看所有命令
make help

# 查看当前版本与标签
make version

# 直接运行
make dev

# 编译单文件二进制（支持 ./mymd --version）
make build

# 构建原生 macOS 应用包（dist/MyMD.app，内置图标与 .md 文件关联）
make bundle

# 打包 macOS 安装镜像（.dmg）
make dmg

# 构建并安装到 /Applications/MyMD.app
make install

# 运行静态检查与单元测试
make check

# 一键发布到 GitHub Release（自动更新版本、打 Tag、构建 arm64/amd64 安装包并上传）
make release v=0.0.1
```

## 开源致谢

编辑器核心排版、KaTeX 公式、Mermaid 图表与纯 Go 矢量 PDF 导出引擎抽取自 [ArcMD](https://github.com/Ciao1019/ArcMD)（MIT License，详见 `LICENSE-ARCMD` 与 `third_party/`）。
