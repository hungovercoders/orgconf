// Package cmd holds the orgconf commands.
package cmd

import (
	"runtime/debug"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/config"
)

// version is set when a release is built.
var version = ""

// toolVersion is the released version, or the module version when the tool
// was installed with go install.
func toolVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// Execute runs the command line.
func Execute() error { return newRoot().Execute() }

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "orgconf",
		Short: "Versioned config for domains, teams, members and business problems",
		Long: `orgconf keeps an organisation's domains, teams, members and business problems in
YAML files, checks them, and releases them as a versioned JSON bundle that
other tools can read.`,
		Version:      toolVersion(),
		SilenceUsage: true,
	}
	root.AddCommand(newInit(), newValidate(), newList(), newGet(), newExport(), newDiff())
	return root
}

func addSource(c *cobra.Command, source *string) {
	c.Flags().StringVarP(source, "source", "s", ".", "config directory, or a released "+config.BundleFile)
}

func printJSON(c *cobra.Command, v any) error {
	data, err := config.ToJSON(v)
	if err != nil {
		return err
	}
	_, err = c.OutOrStdout().Write(data)
	return err
}
