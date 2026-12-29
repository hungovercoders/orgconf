package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/source"
)

func newValidate() *cobra.Command {
	var from string
	c := &cobra.Command{
		Use:   "validate",
		Short: "Check fields, lower snake case and references",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			l, err := source.Load(from)
			if err != nil {
				return err
			}
			conf := l.Config
			fmt.Fprintf(c.OutOrStdout(), "%s is valid (domains: %d, teams: %d, members: %d, problems: %d)\n",
				conf.Name, len(conf.Domains), len(conf.Teams), len(conf.Members), len(conf.Problems))
			return nil
		},
	}
	addLocalSource(c, &from)
	return c
}
