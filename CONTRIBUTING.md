# Contributing to FileCompressor

Thanks for helping. This guide covers setup, the checks to run, and how changes get into `master`.

## Before you start

- For a bug, open an issue with the steps to reproduce it, unless one already exists.
- For a new feature or a bigger change, open an issue first and describe the idea. This saves work on both sides if the change does not fit.
- Small fixes like typos can go straight to a pull request.

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Setup

You need Go 1.25 or newer and Node.js 18.17 or newer.

```bash
git clone https://github.com/latreon/file-composer.git
cd file-composer
go build ./...
cd web-ui && npm install
```

Run the web interface with `./run.sh` from the project root, then open http://localhost:3000. The CLI and desktop app are described in the [README](README.md).

## Making a change

1. Create a branch from `master`. Name it after the kind of change: `fix/...`, `feat/...`, `perf/...` or `docs/...`.
2. Keep the change focused on one thing. Match the style of the code around it.
3. Run the checks below.
4. Open a pull request against `master`. `master` is protected, which means every change goes through a pull request.

## Checks

Go:

```bash
gofmt -w <the Go files you changed>
go vet ./...
go test ./...
```

Some older files are not gofmt-formatted yet. Format only the files your change touches, which keeps the diff readable.

Web interface, from `web-ui`:

```bash
npx tsc --noEmit
npm run build
```

For a change to compression or extraction, also compress a real folder with the CLI and extract it again, then compare the result with the original. For example:

```bash
./build/file-compressor compress ./some-folder test.zip
./build/file-compressor extract test.zip ./restored
diff -r ./some-folder ./restored
```

For a change to the web interface, check it in light and dark mode and at a phone width. The design rules are in `web-ui/DESIGN.md`.

## Commit messages

One line in the form `type(scope): summary`, in lowercase. For example:

```
fix(archiver): keep file permissions when extracting tar.zst
```

Types: `feat`, `fix`, `perf`, `docs`, `refactor`, `test`, `chore`.

## Releases

Releases are automatic. The version and the changelog come from commit messages, which is why the commit format above matters: `feat` raises the minor version, `fix` and `perf` raise the patch version.

After each merge into `master`, a bot keeps a "chore(master): release x.y.z" pull request up to date with the next version and changelog. When a maintainer merges it, GitHub Actions creates the tag and the release and attaches the CLI, API and web downloads.

## Pull requests

Describe what changed and why, and say how you tested it. Add a screenshot for visible changes and numbers for speed changes. Link the issue the pull request closes.
