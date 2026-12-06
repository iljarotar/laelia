package main

import (
	"context"
	"log"
	"os"

	"github.com/iljarotar/laelia/generator"
	"github.com/urfave/cli/v3"
)

var version = "unknown"

func main() {
	cli.VersionFlag = &cli.BoolFlag{
		Name:    "version",
		Aliases: []string{"v"},
		Usage:   "print the version",
	}

	cmd := &cli.Command{
		Name:    "laelia",
		Version: version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "output",
				DefaultText: "path to the build directory",
				Usage:       "specify path to the build directory",
				Value:       ".build",
				Aliases:     []string{"o"},
			},
		},
		Usage:       "generates a static website",
		UsageText:   "laelia <src-dir> -o <build-dir>",
		Description: "static site generator",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			out := cmd.String("output")
			src := cmd.Args().Get(0)
			if src == "" {
				src = "."
			}
			return generator.Generate(src, out)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
