# Anytype TUI

A Proof of Concept (PoC) Terminal User Interface (TUI) for Anytype, built on top of the local API `anytype shell`.

## Prerequisites

- [Anytype](https://anytype.io/) installed and running.
- [Go](https://golang.org/) 1.21+ (to build from source).

## Installation

```bash
go build -o anytui
```

## Usage

```bash
./anytui --phrase "<your seed phrase>"
```

## Features

- [x] Space switching
- [x] Object listing
- [x] Object details viewing
- [x] Markdown rendering
- [x] Authentication with seed phrase

## License

MIT (or check LICENSE file)
