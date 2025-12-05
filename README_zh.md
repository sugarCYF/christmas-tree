# 🎄 智能圣诞树终端动画

![演示](https://img.shields.io/badge/演示-终端动画-green) ![平台](https://img.shields.io/badge/平台-Windows%2FmacOS%2FLinux-blue) ![Go](https://img.shields.io/badge/Go-1.19%2B-00ADD8) ![许可证](https://img.shields.io/badge/许可证-MIT-yellow)

一个用 Go 语言编写的跨平台、智能的终端应用程序，它能在你的终端里绘制一棵自适应、会动的圣诞树！它能自动检测你的操作系统和终端能力，以提供最佳的视觉体验。

---

## ✨ 功能特点

### 🤖 智能自适应
*   **自动检测平台**：识别 Windows、macOS 和 Linux。
*   **自动检测终端能力**：检查是否支持 ANSI 颜色/转义码。
*   **自动适应终端尺寸**：动态调整圣诞树的高度和宽度。
*   **双渲染引擎**：选择最优的渲染方法以确保最佳兼容性。

### 🎨 双渲染模式
| 模式 | 使用时机 | 特性 |
| :--- | :--- | :--- |
| **🎨 ANSI 彩色模式** | 支持完整 ANSI 的现代终端（Windows Terminal, iTerm2, GNOME Terminal 等） | 全彩 RGB 颜色、流畅动画、飘雪效果、精确的光标定位。 |
| **🖥️ 兼容字符模式** | 基础 Windows 控制台 (CMD) 或不支持 ANSI 的终端。 | 纯字符艺术、渲染稳定、通用兼容。无需外部依赖。 |

### 🌟 丰富的视觉效果
*   比例逼真的**动态多层圣诞树**。
*   **闪烁的装饰品**：彩色球体 (`●`,`◎`)、星星 (`★`,`☆`) 和丝带。
*   具有随机图案的**飘雪背景**。
*   具有纹理效果的**动态树干**。
*   会变化的**树下礼物** (`🎁`, `[G]`)。
*   树顶的**闪烁星星**。
*   **轮换的多语言节日祝福**（Merry Christmas!、圣诞快乐！等）。
*   在足够大的终端中显示的**自适应边框**。

### 📊 实时信息显示
在底部显示实时信息：平台、渲染模式、终端尺寸和帧计数器。

---

## 🚀 快速开始

### 环境准备
*   系统上已安装 **Go 1.19 或更高版本**。
*   一个终端应用程序。为获得最佳效果，请使用现代终端，如 **Windows Terminal**、**iTerm2** 或 **GNOME Terminal**。

### 安装与运行
1.  **获取代码**：
    ```bash
    # 方案一：克隆（如果在仓库中）
    # git clone <仓库地址>
    # cd smart-christmas-tree

    # 方案二：只需将 `main.go` 文件复制到一个目录中。
    ```

2.  **运行它**：
    ```bash
    # 使用 Go 直接运行
    go run main.go

    # 或者先构建可执行文件
    go build -o christmas_tree main.go
    # 在 Windows 上： go build -o christmas_tree.exe main.go
    ./christmas_tree
    ```

3.  **欣赏魔法！** 程序将自动启动。按 `Ctrl+C` 可优雅退出。

---

## 🛠️ 为所有平台构建（交叉编译）

使用提供的 `Makefile` 可以轻松地为 macOS、Linux 和 Windows 构建二进制文件。

```bash
# 显示所有可用命令
make help

# 清理构建目录并构建 ALL 平台 (macOS Intel/ARM, Linux 32/64/ARM, Windows 32/64/ARM)
make all

# 仅快速构建最常见平台
make quick

# 专门为 macOS 构建（Intel 和 Apple Silicon）
make darwin

# 专门为 Linux 构建（多种架构）
make linux

# 专门为 Windows 构建（多种架构）
make windows

# 清理构建目录
make clean
