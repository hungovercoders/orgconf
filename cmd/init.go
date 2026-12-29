package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/scaffold"
)

func newInit() *cobra.Command {
	var name, repo string
	c := &cobra.Command{
		Use:   "init [directory]",
		Short: "Create a config repo with examples, a git hook, CI and a release workflow",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			files, err := scaffold.Write(dir, name, repo, toolVersion())
			if err != nil {
				return err
			}
			out := c.OutOrStdout()
			for _, f := range files {
				fmt.Fprintln(out, "created", f)
			}
			fmt.Fprint(out, `
Next, in that directory:
  1. Replace the examples with your own domains, teams, members and problems.
  2. Run: orgconf validate
  3. Turn on the git hook, once per clone: git config core.hooksPath .githooks
  4. If README.md says OWNER/REPO, replace it with your GitHub repo.
`)
			return nil
		},
	}
	c.Flags().StringVar(&name, "name", "", "organisation name in lower snake case (default: from the directory)")
	c.Flags().StringVar(&repo, "repo", "", "GitHub OWNER/REPO it will live in, for the README (default: from the origin remote)")
	return c
}
