# Code Complexity Predictor

![CI](https://github.com/Qyroxen/Code-Complexity-Predictor/actions/workflows/ci.yml/badge.svg)
![CodeQL](https://github.com/Qyroxen/Code-Complexity-Predictor/actions/workflows/codeql.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-yellow.svg)
![Stars](https://img.shields.io/github/stars/Qyroxen/Code-Complexity-Predictor?style=social)
![Issues](https://img.shields.io/github/issues/Qyroxen/Code-Complexity-Predictor)
![PRs](https://img.shields.io/github/issues-pr/Qyroxen/Code-Complexity-Predictor)

> A production-ready CLI tool built with Go

[![Star Badge](https://img.shields.io/github/stars/Qyroxen/Code-Complexity-Predictor?style=social)](https://github.com/Qyroxen/Code-Complexity-Predictor/stargazers)

## What is it?

Code Complexity Predictor is a production-ready CLI tool built with Go. It provides powerful functionality with a beautiful terminal interface.

## Features

- Fast and efficient (written in Go)
- Beautiful CLI with colored output
- Comprehensive documentation
- GitHub Actions CI/CD
- CodeQL security analysis
- Dependabot for dependency updates
- MIT Licensed
- Fully offline - zero cloud dependency

## Quick Start

```bash
# Install
git clone https://github.com/Qyroxen/Code-Complexity-Predictor.git
cd Code-Complexity-Predictor
go build -o codecomplexitypredictor .

# Run
./codecomplexitypredictor --help
```

## CLI Usage

```bash
# Basic usage
./codecomplexitypredictor

# With flags
./codecomplexitypredictor --verbose --output json

# Get help
./codecomplexitypredictor --help
```

## Examples

```bash
# Example 1
./codecomplexitypredictor example1

# Example 2
./codecomplexitypredictor example2 --flag value
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o codecomplexitypredictor .

# Lint
golangci-lint run

# Security scan
codeql analyze
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## Security

For security vulnerabilities, please see [SECURITY.md](SECURITY.md).

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <a href="https://github.com/Qyroxen/Code-Complexity-Predictor/stargazers">
    <img src="https://img.shields.io/github/stars/Qyroxen/Code-Complexity-Predictor?style=social" alt="Star this repo">
  </a>
  <a href="https://github.com/Qyroxen/Code-Complexity-Predictor/forks">
    <img src="https://img.shields.io/github/forks/Qyroxen/Code-Complexity-Predictor?style=social" alt="Fork this repo">
  </a>
  <a href="https://github.com/Qyroxen/Code-Complexity-Predictor/issues">
    <img src="https://img.shields.io/github/issues/Qyroxen/Code-Complexity-Predictor" alt="Issues">
  </a>
  <a href="https://github.com/Qyroxen/Code-Complexity-Predictor/pulls">
    <img src="https://img.shields.io/github/issues-pr/Qyroxen/Code-Complexity-Predictor" alt="Pull Requests">
  </a>
</p>
