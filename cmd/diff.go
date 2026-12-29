package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/config"
	"github.com/hungovercoders/orgconf/internal/source"
)

func newDiff() *cobra.Command {
	var asJSON, next bool
	c := &cobra.Command{
		Use:   "diff <old> [new]",
		Short: "Show what changed and which version bump it needs",
		Long: `Show what changed and which version bump it needs. Each side is a config
directory, a released bundle or github:OWNER/REPO, and the new side defaults to
this directory.

  major  an id, a role or the organisation's name was removed or renamed
  minor  something was added, deprecated, or now relates to something else
  patch  only names, descriptions, links or handles changed`,
		Example: "  orgconf diff previous/orgconf.json --next",
		Args:    cobra.RangeArgs(1, 2),
		RunE: func(c *cobra.Command, args []string) error {
			old, err := source.Load(args[0])
			if err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			newer := "."
			if len(args) == 2 {
				newer = args[1]
			}
			current, err := source.Load(newer)
			if err != nil {
				return fmt.Errorf("%s: %w", newer, err)
			}
			from, to := old.Config, current.Config
			changes, bump, err := config.Diff(from, to)
			if err != nil {
				return err
			}
			out := c.OutOrStdout()
			switch {
			case next:
				if bump == config.None {
					return fmt.Errorf("nothing changed since %s, so there is no next version", from.Version)
				}
				v, err := config.NextVersion(from.Version, bump)
				if err != nil {
					return fmt.Errorf("the old side has no release version: %w", err)
				}
				fmt.Fprintln(out, v)
			case asJSON:
				return printJSON(c, map[string]any{"bump": bump, "changes": changes})
			case bump == config.None:
				fmt.Fprintln(out, "No changes.")
			default:
				for _, change := range changes {
					fmt.Fprintln(out, "-", change)
				}
				fmt.Fprintf(out, "\nSuggested bump: %s\n", bump)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	c.Flags().BoolVar(&next, "next", false, "print only the next version, worked out from the old bundle's")
	c.MarkFlagsMutuallyExclusive("json", "next")
	return c
}
