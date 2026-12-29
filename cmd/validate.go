package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/config"
)

func newValidate() *cobra.Command {
	var source string
	c := &cobra.Command{
		Use:   "validate",
		Short: "Check fields, lower snake case and references",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			conf, err := config.Load(source)
			if err != nil {
				return err
			}
			fmt.Fprintf(c.OutOrStdout(), "%s is valid (domains: %d, teams: %d, members: %d, problems: %d)\n",
				conf.Name, len(conf.Domains), len(conf.Teams), len(conf.Members), len(conf.Problems))
			return nil
		},
	}
	addSource(c, &source)
	return c
}
