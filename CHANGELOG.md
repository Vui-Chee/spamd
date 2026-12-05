## 0.1.6

### New Features

* Running `spamd` without arguments opens every visible `*.md` file in the current directory. Pass file paths to preview a specific selection.

### Fixes

* Preview URLs now handle filenames containing spaces or characters such as `#` and `?`.
* Fixed a shutdown hang after suspending and resuming `spamd`. A second Ctrl-C can interrupt shutdown if it stalls.
* A failed preview connection or refresh now affects only that tab. Other previews keep running.

### Installation and Builds

* Moved the installer and binary downloads to [tool-releases](https://github.com/Vui-Chee/tool-releases/tree/master/hammers/spamd). Prebuilt binaries cover macOS on Apple Silicon and Intel, and Linux on x86-64 and 32-bit ARM. Windows binaries are no longer included.
* Building from source now requires Go 1.25 or later. The test and release workflows use the Go version declared in `go.mod`.

## 0.1.5

* Fixed issue where spam clicking breaks copy code button.

## 0.1.4

### New Features

* Copy code button for each code block

### Fixes

* Display SVG images
* Fix issue where HTTPS source images are not being displayed 

## 0.1.1

### New Features

* Add `-v` option to display version

### Bug Fixes

* Address installation (`go get ...` or `go install ...`) failure due to missing static folder

## 0.1.0

Initial release.

### Initial Features

* Preview rendered markdowns as you edit
* Open multiple markdown documents easily (using your default browser)
* Only render contents when you visit tab/window
* Can change code block color theme :rainbow:
* Light/Dark toggle :sunny:/:new_moon:
* Auto-close tabs when the server is closed
