package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:                  "myapp",
		EnableShellCompletion: true,
		Commands: []*cli.Command{
			{Name: "db:migrate", Usage: "run migrations"},
			{
				Name: "sync",
				ShellComplete: func(_ context.Context, cmd *cli.Command) {
					fmt.Fprintln(cmd.Root().Writer, "plain value")
					fmt.Fprintln(cmd.Root().Writer, "colon:value")
					fmt.Fprintln(cmd.Root().Writer, `escaped\:value`)
					fmt.Fprintln(cmd.Root().Writer, "space value:description with spaces")
				},
			},
		},
	}
	_ = cmd.Run(context.Background(), os.Args)
}
