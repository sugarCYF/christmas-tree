# 🎄 Smart Christmas Tree Terminal Animation

![Demo](https://img.shields.io/badge/Demo-Terminal_Animation-green) ![Platform](https://img.shields.io/badge/Platform-Windows%2FmacOS%2FLinux-blue) ![Go](https://img.shields.io/badge/Go-1.19%2B-00ADD8) ![License](https://img.shields.io/badge/License-MIT-yellow)

A cross-platform, intelligent Go application that draws an animated, self-adapting Christmas tree right in your terminal! It automatically detects your system and terminal capabilities to deliver the best possible visual experience.

---

## ✨ Features

### 🤖 Smart Adaptation
*   **Auto-detects Platform**: Recognizes Windows, macOS, and Linux.
*   **Auto-detects Terminal Capabilities**: Checks for ANSI color/escape code support.
*   **Auto-adapts to Terminal Size**: Dynamically adjusts the tree's height and width.
*   **Dual Rendering Engines**: Chooses the optimal method for maximum compatibility.

### 🎨 Dual Rendering Modes
| Mode | When Used | Features |
| :--- | :--- | :--- |
| **🎨 ANSI Color Mode** | Modern terminals with full ANSI support (Windows Terminal, iTerm2, GNOME Terminal, etc.) | Full RGB colors, smooth animations, falling snow, precise cursor positioning. |
| **🖥️ Compatible Mode** | Basic Windows Console (CMD) or terminals without ANSI support. | Pure character art, stable rendering, universal compatibility. No external dependencies. |

### 🌟 Rich Visual Effects
*   **Animated Multi-layered Tree** with realistic proportions.
*   **Blinking Decorations**: Colored balls (`●`,`◎`), stars (`★`,`☆`), and ribbons.
*   **Falling Snow Background** with random patterns.
*   **Animated Trunk** with textured appearance.
*   **Gifts Under the Tree** (`🎁`, `[G]`) that change.
*   **Twinkling Star** on the treetop.
*   **Cycling Multilingual Greetings** (Merry Christmas!, 圣诞快乐!, etc.).
*   **Adaptive Border** that appears in large enough terminals.

### 📊 Live Information Display
Shows real-time info at the bottom: Platform, Render Mode, Terminal Size, and Frame Counter.

---

## 🚀 Quick Start

### Prerequisites
*   **Go 1.19 or higher** installed on your system.
*   A terminal application. For best results, use a modern one like **Windows Terminal**, **iTerm2**, or **GNOME Terminal**.

### Installation & Running
1.  **Get the code**:
    ```bash
    # Option 1: Clone (if in a repo)
    # git clone <repository-url>
    # cd smart-christmas-tree

    # Option 2: Simply copy the `main.go` file to a directory.
    ```

2.  **Run it**:
    ```bash
    # Run directly with Go
    go run main.go

    # Or build an executable first
    go build -o christmas_tree main.go
    # On Windows: go build -o christmas_tree.exe main.go
    ./christmas_tree
    ```

3.  **Watch the magic!** The program starts automatically. Press `Ctrl+C` to exit gracefully.

---

## 🛠️ Building for All Platforms (Cross-compilation)

Use the provided `Makefile` to easily build binaries for macOS, Linux, and Windows.

```bash
# Show all available commands
make help

# Clean build directory and build for ALL platforms (macOS Intel/ARM, Linux 32/64/ARM, Windows 32/64/ARM)
make all

# Quick build for the most common platforms only
make quick

# Build specifically for macOS (Intel & Apple Silicon)
make darwin

# Build specifically for Linux (multiple architectures)
make linux

# Build specifically for Windows (multiple architectures)
make windows

# Clean up the build directory
make clean
