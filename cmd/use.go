package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/source"
)

func newUse() *cobra.Command {
	var unset bool
	c := &cobra.Command{
		Use:   "use [source]",
		Short: "Set the config that list and get read by default",
		Long: `Set the config that list and get read when you are not in a config repo. It is
saved for you alone, on this computer. Without a source, show the current one.

A GitHub source follows the latest release unless you give it a version.`,
		Example: `  orgconf use github:acme/acme_config
  orgconf use github:acme/acme_config@v1.2.0
  orgconf use --unset`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			out := c.OutOrStdout()
			switch {
			case unset && len(args) > 0:
				return fmt.Errorf("give a source or --unset, not both")
			case unset:
				if err := source.ClearDefault(); err != nil {
					return err
				}
				fmt.Fprintln(out, "no default config")
				return nil
			case len(args) == 0:
				saved, err := source.Default()
				if err != nil {
					return err
				}
				if saved == "" {
					saved = "no default config"
				}
				fmt.Fprintln(out, saved)
				return nil
			}
			// Read it first, so that a typo is never saved.
			if _, err := load(c, args[0]); err != nil {
				return err
			}
			saved, err := source.SetDefault(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(out, "default config is now", saved)
			return nil
		},
	}
	c.Flags().BoolVar(&unset, "unset", false, "forget the default")
	return c
}

// load reads a source and says on stderr which config it was, so that the
// results on stdout stay clean.
func load(c *cobra.Command, spec string) (*source.Loaded, error) {
	l, err := source.Load(spec)
	if err != nil {
		return nil, err
	}
	if l.Warning != "" {
		fmt.Fprintln(c.ErrOrStderr(), "warning:", l.Warning)
	}
	fmt.Fprintln(c.ErrOrStderr(), "using", l.From)
	return l, nil
}
