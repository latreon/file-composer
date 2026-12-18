# FileCompressor

Make files smaller from the command line, a desktop app or the browser. Written in Go, with a Next.js web interface.

![Compressing a 5.4 MB CSV file to 1.5 MB in the web interface](docs/demo.gif)

## Features

- Three interfaces: a CLI for scripts, a native desktop app built with Fyne, and a web interface with drag and drop.
- ZIP archives that open everywhere. Large files are compressed on all CPU cores, small files in parallel, and files that are already compressed (photos, video, audio, archives) are stored as they are.
- TAR.ZST archives for the smallest size. They need the `zstd` tool to open, for example `zstd -dc archive.tar.zst | tar -x`.
- PDF, PNG and JPG optimization. PDF uses Ghostscript when it is installed and pdfcpu otherwise. Image output is lossy and scales large images down, then runs through `jpegtran` or `oxipng` when they are installed.
- Extraction of ZIP and TAR.ZST archives.
- Upload checks in the web interface. Every file is read all the way through, including every stream inside a PDF and every file inside a ZIP or Office document. Programs, scripts, web pages, Office macros, PDFs with JavaScript, attachments or hidden payloads, files that don't match their extension, decompression bombs, and archives that can't be scanned are rejected.
- Web interface in light and dark mode, with upload progress and a before and after size comparison.

## Speed

Measured on an Apple M4 (10 cores) with the CLI, compressing a 419 MB folder of 19,273 source files:

| Version | Time | Output |
|---|---|---|
| Before parallel compression | 16.5 s | 108.2 MB ZIP |
| Now, ZIP | 2.1 s | 108.9 MB ZIP |
| Now, TAR.ZST | 11.1 s | 59.5 MB TAR.ZST |

## Download

Every [release](https://github.com/latreon/file-composer/releases) has ready-made downloads for macOS, Linux and Windows, on Intel (`amd64`) and ARM (`arm64`), with a `checksums.txt` to verify them:

- `file-compressor_<version>_<os>_<arch>`: the CLI.
- `file-compressor-api_<version>_<os>_<arch>`: the API for the web interface.
- `file-compressor-web_<version>.zip`: the built web interface. Unzip it, run `npm ci --omit=dev && npx next start`, and start the API next to it on port 8080.

On macOS, run `xattr -d com.apple.quarantine file-compressor` once if the system blocks the downloaded binary.

To build from source instead, read on.

## Requirements

- Go 1.25 or newer
- Node.js 18.17 or newer, for the web interface
- A graphics environment (macOS, Windows, X11 or Wayland), for the desktop app
- Optional: Ghostscript for better PDF results, `jpegtran` and `oxipng` for smaller images

## Getting started

```bash
git clone https://github.com/latreon/file-composer.git
cd file-composer
make build       # CLI in build/file-compressor
make build-gui   # desktop app in build/file-compressor-gui
```

### Command line

```bash
./build/file-compressor compress <source> <destination> [format]
./build/file-compressor extract <archive> <destination>
```

Formats: `zip` (default), `tar.zst`, `pdf`, `png`, `jpg`, `jpeg`. For example:

```bash
./build/file-compressor compress ./photos photos.tar.zst tar.zst
```

### Desktop app

```bash
make run-gui
```

### Web interface

```bash
./run.sh
```

This starts the API on http://localhost:8080 and the web interface on http://localhost:3000. Uploads are limited to 100 MB. An hourly cleanup deletes uploaded and compressed files once they are an hour old.

To run the two parts on their own:

```bash
go run ./cmd/api
cd web-ui && npm install && npm run dev
```

## Project structure

| Path | Purpose |
|---|---|
| `cmd/file-compressor` | CLI |
| `cmd/gui` | Desktop app (Fyne) |
| `cmd/api` | REST API for the web interface |
| `pkg/archiver` | Compression and extraction |
| `pkg/utils` | Parallel deflate writer and progress tracking |
| `web-ui` | Next.js web interface |
| `uploads`, `compressed` | Temporary files of the API |

`./clean.sh` removes build output and temporary files.

## Roadmap

- 7z support
- AES-256 encryption
- Archive splitting
- Selective extraction

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) to get set up, and follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## License

[MIT](LICENSE)
