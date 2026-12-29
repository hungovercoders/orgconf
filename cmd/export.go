package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/config"
	"github.com/hungovercoders/orgconf/internal/source"
)

func newExport() *cobra.Command {
	var from, release, out string
	c := &cobra.Command{
		Use:   "export",
		Short: "Build the JSON bundle that other tools read",
		Long: `Build the JSON bundle that other tools read. It is printed, or with --out it is
written to a directory with its JSON Schema and checksums, ready to release.`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			l, err := source.Load(from)
			if err != nil {
				return err
			}
			conf := l.Config
			if release != "" {
				if conf.Version, err = config.ParseVersion(release); err != nil {
					return err
				}
			}
			if out == "" {
				return printJSON(c, conf)
			}
			if err := config.Export(conf, out); err != nil {
				return err
			}
			fmt.Fprintf(c.OutOrStdout(), "exported %s %s to %s\n", conf.Name, conf.Version, out)
			return nil
		},
	}
	addLocalSource(c, &from)
	// Not --version, which prints the tool's own version on the root command.
	c.Flags().StringVar(&release, "release", "", "version of the data, like 1.2.0")
	c.Flags().StringVarP(&out, "out", "o", "", "directory to write the release files to")
	return c
}
