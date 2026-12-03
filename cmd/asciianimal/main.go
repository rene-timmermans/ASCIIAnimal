package main

import (
	"flag"
	"fmt"
	"log"
	"runtime/debug"
	"strings"

	"github.com/rene-timmermans/asciianimal/internal/app"
	"github.com/rene-timmermans/asciianimal/internal/config"
)

// version is set at build time by the Makefile and the release builds
// (-ldflags "-X main.version=..."). go install does not set it; then the
// module version Go records in the binary is used.
var version = ""

// resolveVersion picks the version to report: the one set at build time,
// else the module version from go install (v0.5.0 becomes 0.5.0), else dev.
func resolveVersion(set string, info *debug.BuildInfo, ok bool) string {
	if set != "" {
		return set
	}
	if ok && info != nil {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	preview := flag.Bool("preview", false, "preview every species, mood and care animation without loading your pet")
	flag.Parse()
	if *showVersion {
		info, ok := debug.ReadBuildInfo()
		fmt.Println("asciianimal " + resolveVersion(version, info, ok))
		return
	}

	if *preview {
		if err := app.RunArtPreview(); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	a := app.NewApp(cfg)
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
