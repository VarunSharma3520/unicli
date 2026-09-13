package main

import (
	"fmt"
	"os"

	"github.com/VarunSharma3520/unicli/internal/ir"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: valid_ir <package-dir> [...]")
		os.Exit(2)
	}
	failed := false
	for _, dir := range os.Args[1:] {
		issues := ir.ValidatePackage(dir)
		errs, warns := 0, 0
		for _, is := range issues {
			fmt.Printf("%s%c%s\n", dir, os.PathSeparator, is.String())
			if is.Warning {
				warns++
			} else {
				errs++
			}
		}
		if errs > 0 {
			fmt.Printf("%s: %d error(s), %d warning(s)\n", dir, errs, warns)
			failed = true
		} else if warns > 0 {
			fmt.Printf("%s: ok with %d warning(s)\n", dir, warns)
		} else {
			fmt.Printf("%s: ok\n", dir)
		}
	}
	if failed {
		os.Exit(1)
	}
}
