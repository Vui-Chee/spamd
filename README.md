<h1 align="center">spamd</h1>

<p align="center">
  Preview multiple Markdown files in your browser as you edit.
</p>

<hr>

`spamd` serves GitHub-flavored Markdown from your working directory. Each file opens in its own browser tab and renders when you visit it. You can switch between light and dark mode and choose a syntax-highlighting theme for code blocks.

![Markdown preview in spamd](assets/demo.png)

## Why?

When a change spans a README and several guides, you can preview them together before committing. Start `spamd` once, keep editing in your usual editor, and switch tabs to review each document.

## Install

On macOS or Linux, download and run the installer:

```sh
curl -fsSL https://raw.githubusercontent.com/Vui-Chee/tool-releases/master/hammers/spamd/install.sh -o install-spamd.sh && sh install-spamd.sh
```

The installer places `spamd` in `/usr/local/bin`. For manual downloads, supported platforms, and a user-local installation, see the [installation guide](https://github.com/Vui-Chee/tool-releases/tree/master/hammers/spamd).

To install from a source checkout with Go, run `go install .` in the repository root.

## Usage

Run `spamd` in a directory containing a `README.md` to preview it. To open specific files or all Markdown files in a directory, pass their paths:

```sh
spamd README.md CHANGELOG.md
spamd sample-markdowns/*.md
```

Use `spamd --help` to see the available options. Press **Ctrl-C** to stop the server and close its preview tabs.

## Development

Run a preview from the checkout:

```sh
go run . README.md
```

Run the tests and build a local binary:

```sh
go test ./...
go build -ldflags="-s -w" .
```

The binary embeds the frontend from `service/frontend`. Its stylesheet includes customizations to the output of [generate-github-markdown-css](https://github.com/sindresorhus/generate-github-markdown-css).

## Contributing

Check the open issues or start a discussion about your feature or bug. Fork the repository, make your changes, and open a pull request.
