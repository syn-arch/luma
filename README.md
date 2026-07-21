# 🗺️ luma

`luma` is a blazing fast, lightweight, and completely portable Command Line Interface (CLI) local development server manager for Windows. Built using Go, it orchestrates **Apache**, **PHP**, and **MySQL** services without the heavy overhead or bloated GUIs of traditional environments.

With near-zero idle RAM usage, `luma` gives you total control of your development stack straight from your favorite terminal.

---

## ✨ Features

- ⚡ **Instant Version Switching:** Swap PHP and MySQL versions in under a second using native Windows Symbolic Links.
- 🪶 **Ultra Lightweight:** Written in pure Go. Compiles to a single binary with zero background daemon overhead.
- 🔒 **Safe Database Shutdown:** Uses graceful MySQL administrations commands to prevent table crashes and data corruption.
- 📦 **100% Portable:** Carry your entire production stack, configurations, and projects on a single thumb drive.

---

## 🔨 Build

Requires Go 1.26+ and gcc (for tray icon support). Build from project root:

### 1. Embed icon into binary (optional)

Makes `.exe` show custom icon in File Explorer. Run once:

```bash
go install github.com/akavel/rsrc@latest
rsrc -ico src/assets/luma.ico -o src/luma.syso
```

Commit `src/luma.syso` — rebuilds keep the icon without re-running `rsrc`.

### 2. Build

```bash
# Console binary (CLI commands: start, stop, status, autostart, etc.)
go build -o build/luma.exe ./src

# GUI tray binary (no console window — runs in system tray)
go build -ldflags="-H windowsgui" -o build/luma-tray.exe ./src
```

Tray icon (`src/assets/luma.ico`) is embedded via `//go:embed` — no external file needed at runtime.

---

## 📂 Core Directory Structure

For `luma` to function properly, extract your binaries matching the naming convention below:

```text
/luma
├── /build
│   └── luma.exe          # Compiled binary
├── /src                  # Go source code
│   ├── main.go
│   ├── services.go
│   ├── autostart.go
│   ├── php.go
│   └── mysql.go
├── /bin
│   ├── /apache           # Fixed Apache server installation
│   ├── /php
│   │   ├── /php-8.1
│   │   ├── /php-8.3
│   │   └── /current      # Dynamic Symlink managed by luma
│   └── /mysql
│       ├── /mysql-8.0
│       ├── /mysql-8.4
│       └── /current      # Dynamic Symlink managed by luma
└── /www                  # Your local projects & phpMyAdmin
```
