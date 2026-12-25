// CarryOn carries installed Steam and Epic games between two computers on USB drives.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"carryon/internal/shell"
)

//go:embed ui
var uiFiles embed.FS

// Version is replaced at build time.
var Version = "dev"

func main() {
	browser := flag.Bool("browser", false, "open the interface in a browser instead of a window")
	ver := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *ver {
		fmt.Println("CarryOn", Version)
		return
	}
	ui, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		panic(err)
	}
	if err := run(shell.New(ui, Version), *browser); err != nil {
		showError(err)
		os.Exit(1)
	}
}
