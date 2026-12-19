package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/lifei6671/winc-gomod-lsp/internal/lsp"
)

func main() {
	stdio := flag.Bool("stdio", false, "serve LSP over stdin/stdout")
	indirect := flag.Bool("check-indirect", os.Getenv("GOMOD_LSP_CHECK_INDIRECT") == "true", "also check indirect dependencies for updates")
	version := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *version {
		fmt.Printf("gomod-lsp %s %s %s/%s\n", lsp.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return
	}
	if !*stdio || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	os.Exit(lsp.Serve(os.Stdin, os.Stdout, *indirect))
}
