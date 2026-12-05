package browser

import (
	"flag"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"spamd/internal/sys"
)

type BrowserDelegate struct {
	cmd *exec.Cmd
}

func (b BrowserDelegate) Start() error {
	return b.cmd.Start()
}

func Commands(url string) sys.Commands {
	return sys.Commands{
		"linux":   BrowserDelegate{cmd: exec.Command("xdg-open", url)},
		"windows": BrowserDelegate{cmd: exec.Command("rundll32", "url.dll,FileProtocolHandler", url)},
		"darwin":  BrowserDelegate{cmd: exec.Command("open", url)},
	}
}

func MassOpen(baseUrl string, nobrowser bool) {
	paths := flag.Args()
	if len(paths) == 0 {
		if nobrowser {
			return
		}
		entries, err := os.ReadDir(".")
		if err != nil {
			sys.Eprintf("Cannot list Markdown files: %v\n", err)
			return
		}
		for _, entry := range entries {
			name := entry.Name()
			if !entry.IsDir() && !strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".md") {
				paths = append(paths, name)
			}
		}
	}

	for _, path := range paths {
		if !sys.IsFileWithExt(path, ".md") {
			sys.Eprintf("%s is not a markdown document.\n", path)
			continue
		}
		if !nobrowser {
			target := url.URL{Path: "/" + path}
			go sys.Exec(Commands(baseUrl + target.EscapedPath()))
		}
	}
}
