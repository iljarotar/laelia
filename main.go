package main

import (
	"context"
	"log"
	"os"

	"github.com/iljarotar/laelia/generate"
	"github.com/iljarotar/laelia/server"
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
		Commands: []*cli.Command{
			{
				Name: "generate",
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
				UsageText:   "generate <src-dir> -o <build-dir>",
				Description: "static site generator",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					out := cmd.String("output")
					src := cmd.Args().Get(0)
					if src == "" {
						src = "."
					}
					return generate.Generate(src, out)
				},
			},
			{
				Name: "serve",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:        "directory",
						DefaultText: "path to the build directory to serve",
						Usage:       "specify path to the build directory",
						Value:       ".build",
						Aliases:     []string{"d"},
					},
					&cli.StringFlag{
						Name:        "port",
						DefaultText: "port to listen on",
						Usage:       "specify the port to listen on",
						Value:       "3000",
						Aliases:     []string{"p"},
					},
				},
				Usage:       "serves files from the build directory statically",
				UsageText:   "serve -d <build-dir>",
				Description: "static file server for development",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					dir := cmd.String("directory")
					port := cmd.String("port")
					return server.Serve(dir, port)
				},
			},
		},
		Description: "static site generator",
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
