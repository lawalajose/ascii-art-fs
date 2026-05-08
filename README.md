# ASCII Art FS

> A Go CLI tool that renders text as ASCII art using banner templates — with file system (fs) API integration.

---

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Available Banners](#available-banners)
- [Examples](#examples)
- [Project Structure](#project-structure)
- [How It Works](#how-it-works)
- [Testing](#testing)
- [Allowed Packages](#allowed-packages)
- [Learning Objectives](#learning-objectives)
- [Contributing](#contributing)

---

## Overview

**ASCII Art FS** is the file system extension of the classic `ascii-art` project. It takes a string and a banner template name as input, then renders the string as ASCII art using characters defined in the chosen banner file.

This variant leverages Go's **`fs` (file system) API** to read and manage banner assets, making it a clean and idiomatic Go implementation.

---

## Features

- Render any printable ASCII string as large ASCII art
- Support for multiple banner styles (`standard`, `shadow`, `thinkertoy`, and more)
- Robust input validation with a user-friendly usage message
- Backward compatible — works with a single `[STRING]` argument (defaults to `standard`)
- Built using only Go's standard library

---

## Installation

**Prerequisites:** Go 1.16 or later (for `fs` API support)

```bash
# Clone the repository
git clone https://acad.learn2earn.ng/git/lajose/ascii-art-fs.git

# Navigate into the project
cd ascii-art-fs
```

No additional dependencies are required — the project uses only Go's standard library.

---

## Usage

```bash
go run . [STRING] [BANNER]
```

| Argument  | Description                                      | Required |
|-----------|--------------------------------------------------|----------|
| `STRING`  | The text to render as ASCII art                  | Yes      |
| `BANNER`  | The banner template to use (e.g. `standard`)     | No       |

> If `[BANNER]` is omitted, the program defaults to the `standard` banner.

**Invalid usage** will print the following message and exit:

```
Usage: go run . [STRING] [BANNER] EX: go run . something standard
```

---

## Available Banners

| Banner       | Description                                      |
|--------------|--------------------------------------------------|
| `standard`   | Clean block-style characters                     |
| `shadow`     | Characters with a shadow effect                  |
| `thinkertoy` | Lightweight, line-drawn characters               |

> Additional banner files can be added by placing them in the `banners/` directory.

---

## Examples

### Standard banner

```bash
go run . "hello" standard
```

```
 _          _   _          
| |        | | | |         
| |__   ___| | | | ___     
| '_ \ / _ \ | | |/ _ \    
| | | |  __/ | | | (_) |   
|_| |_|\___|_| |_|\___/    
                           
```

### Shadow banner

```bash
go run . "Hello There!" shadow
```

```
                                                                                  
_| _|                  _|  _|                  _|_|_|_|  _|                            
_|    _|_|    _|  _|_|    _|_|      _|_|         _|    _|_|_|_|    _|_|    _|  _|_|   _|_|   
_|_|_|_|  _|_|_|_|  _|  _|  _|  _|_|_|_|        _|    _|    _|  _|_|_|_|  _|_|      _|_|_|_|  
_|  _|    _|          _|  _|      _|             _|    _|    _|  _|        _|        _|        
_|  _|      _|_|_|  _|  _|          _|_|_|       _|      _|_|_|    _|_|_|  _|          _|_|_|  
```

### Thinkertoy banner

```bash
go run . "Hello There!" thinkertoy
```

```
o  o     o o o     o-O-o o   o     o o
|  |     | | |       |   |   |     | |
O--O o-o | | | o-o   |   O--o o-o  o-O-o o-o o-o o-o o
|  | |-' | | | | |   |   |  | |-'  | |   |-' | |-' |  
o  o o-o o o o o-o   o   o  o o-o  o o   o-o o o-o O  
```

---

## Project Structure

```
ascii-art-fs/
├── main.go              # Entry point — argument parsing and output
├── internal/
│   ├── ascii.go           # Core rendering logic using the fs API
│   └── ascii_test.go      # Unit tests for rendering functions
├── banners/
│   ├── standard.txt     # Standard banner template
│   ├── shadow.txt       # Shadow banner template
│   └── thinkertoy.txt   # Thinkertoy banner template
└── README.md
```

---

## How It Works

1. **Argument parsing** — `main.go` validates the number and format of arguments.
2. **Banner loading** — The program uses Go's `fs` API (`embed.FS` or `os.DirFS`) to open and read the requested banner file from the `banners/` directory.
3. **Character mapping** — Each banner file encodes ASCII characters (from space `0x20` to tilde `0x7E`) as 8-line tall text blocks, separated by newlines.
4. **Rendering** — The input string is broken into individual characters; each character's 8 art lines are retrieved and assembled side-by-side, row by row.
5. **Output** — The final result is printed to `stdout`.

### Banner File Format

Each banner file contains ASCII art for characters in order from space (` `) to tilde (`~`). Each character occupies exactly **8 lines**, and characters are separated by a single blank line.

---

## Testing

Unit tests are included for the core rendering logic. Run them with:

```bash
go test ./...
```

To run tests with verbose output:

```bash
go test -v ./...
```

### What is tested

- Correct rendering of individual characters
- Handling of multi-character strings
- Newline (`\n`) support within strings
- Edge cases: empty strings, spaces, special characters
- Invalid banner name handling

---

## Allowed Packages

Only Go's **standard library** packages are used:

- `fmt` — formatted I/O
- `os` — program exit and stderr
- `strings` — string manipulation
- `embed` / `io/fs` — file system API for reading banner assets

---

## Learning Objectives

This project is designed to help you learn:

- ✅ **Go's `fs` (file system) API** — reading files using `embed.FS` or `os.DirFS`
- ✅ **Data manipulation** — parsing and mapping structured text data
- ✅ **CLI argument handling** in Go
- ✅ **Unit testing** with Go's built-in `testing` package
- ✅ **Good code practices** — clean structure, separation of concerns, readable code

---

## Contributing

Contributions are welcome! To contribute:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Commit your changes (`git commit -m 'Add my feature'`)
4. Push to the branch (`git push origin feature/my-feature`)
5. Open a Pull Request

Please make sure all tests pass before submitting a PR.

---

