# 📝 tdo

A beautiful, lightning-fast terminal-based todo manager built with Go and Bubble Tea.

![GitHub release](https://img.shields.io/github/release/vairabarath/tdo.svg)
![License](https://img.shields.io/github/license/vairabarath/tdo)
![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.21-blue)

## ✨ Features

- 📁 **Multi-Project Management** - Organize tasks across different projects
- ✅ **Intuitive Interface** - Vim-style keybindings for lightning-fast navigation
- 💾 **Auto-save** - Never lose your work with automatic persistence
- 🎨 **Beautiful UI** - Clean, colorful terminal interface
- ⚡ **Blazing Fast** - Written in Go, starts instantly
- 🔒 **Privacy First** - All data stored locally in JSON format
- 🔄 **Smart Backups** - Automatic timestamped backups

## 🚀 Installation

### Download Binary

Download the latest release for your platform:

**Linux:**

```sh
curl -L https://github.com/vairabarath/tdo/releases/latest/download/tdo_Linux_x86_64.tar.gz | tar xz
sudo mv tdo /usr/local/bin/
```

**macOS:**

```sh
curl -L https://github.com/vairabarath/tdo/releases/latest/download/tdo_Darwin_x86_64.tar.gz | tar xz
sudo mv tdo /usr/local/bin/
```

**Windows:**

Download `tdo_Windows_x86_64.zip` from [releases](https://github.com/vairabarath/tdo/releases)

### From Source

```sh
git clone https://github.com/vairabarath/tdo.git
cd tdo
go build -o tdo main.go
sudo mv tdo /usr/local/bin/
```

## 📖 Usage

tdo # Launch the app
tdo --version # Show version
tdo --help # Show help

### Keybindings

#### Project View
- `j/k` or `↑/↓` - Navigate
- `Enter` - Open project
- `a` or `n` - Add project
- `d` - Delete project
- `w` - Save manually
- `q` - Quit

#### Todo View
- `j/k` or `↑/↓` - Navigate
- `Space/Enter` - Toggle completion
- `a` or `n` - Add todo
- `d` - Delete todo
- `b/Esc` - Back to projects
- `q` - Quit

## 💾 Data Storage

Data is stored in `~/.tdo/tdo-data.json`

Backups: `~/.tdo/tdo-data.json.backup_YYYYMMDD_HHMMSS`

## 🛠️ Development
