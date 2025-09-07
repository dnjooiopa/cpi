# CPI - Image Compression CLI

A command-line tool for compressing images to desired output size (MB or percent).

## Features

- Compress images to desired output size (MB or percent)

## Installation

### From Source

```bash
git clone https://github.com/dnjooiopa/cpi.git
cd cpi
go build -o cpi main.go
```

### Using Go Install

```bash
go install github.com/dnjooiopa/cpi@latest
```

## Usage

### Basic Syntax

```bash
cpi [OPTIONS] <input>
```

### Arguments

- `<input>` - Path to input image file or directory
- `[output]` - Path to output file or directory (optional)

### Options

| Flag        | Short | Description                                          | Default  |
| ----------- | ----- | ---------------------------------------------------- | -------- |
| `--size`    | `-s`  | Target size in MB or percentage (e.g., "2MB", "50%") | Required |
| `--quality` | `-q`  | JPEG quality (1-100)                                 | 85       |
| `--help`    | `-h`  | Show help information                                | -        |
| `--version` | `-V`  | Show version information                             | -        |

### Examples

#### Compress a single image to 2MB

```bash
cpi --size 2MB input.jpg
```

#### Compress image to 50% of original size

```bash
cpi --size 50% photo.jpg
```

## Supported Formats

### Input Formats

- JPEG (.jpg, .jpeg)

### Output Formats

- JPEG (.jpg, .jpeg)
