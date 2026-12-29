package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"github.com/hungovercoders/orgconf/internal/config"
)

func newList() *cobra.Command {
	var source string
	var asJSON bool
	c := &cobra.Command{
		Use:       "list <domains|teams|members|problems>",
		Short:     "List the entries of one kind",
		Args:      cobra.ExactArgs(1),
		ValidArgs: config.Kinds,
		RunE: func(c *cobra.Command, args []string) error {
			kind, err := config.ParseKind(args[0])
			if err != nil {
				return err
			}
			conf, err := config.Load(source)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(c, conf.Entries(kind))
			}
			w := tabwriter.NewWriter(c.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSTATUS\tNAME")
			for _, e := range conf.Common(kind) {
				fmt.Fprintf(w, "%s\t%s\t%s\n", e.ID, e.Status, e.Name)
			}
			return w.Flush()
		},
	}
	addSource(c, &source)
	c.Flags().BoolVar(&asJSON, "json", false, "print whole entries as JSON")
	return c
}

func newGet() *cobra.Command {
	var source string
	var asJSON bool
	c := &cobra.Command{
		Use:     "get <domain|team|member|problem> <id>",
		Short:   "Show one entry",
		Example: "  orgconf get team payments_platform --json",
		Args:    cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			kind, err := config.ParseKind(args[0])
			if err != nil {
				return err
			}
			conf, err := config.Load(source)
			if err != nil {
				return err
			}
			for i, e := range conf.Common(kind) {
				if e.ID != args[1] {
					continue
				}
				entry := conf.Entries(kind)[i]
				if asJSON {
					return printJSON(c, entry)
				}
				data, err := yaml.Marshal(entry)
				if err != nil {
					return err
				}
				_, err = c.OutOrStdout().Write(data)
				return err
			}
			return fmt.Errorf("%q is not in %s: see 'orgconf list %s'", args[1], kind, kind)
		},
	}
	addSource(c, &source)
	c.Flags().BoolVar(&asJSON, "json", false, "print JSON instead of YAML")
	return c
}
