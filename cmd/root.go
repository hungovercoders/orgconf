// Package cmd holds the orgconf commands.
package cmd

import (
	"runtime/debug"

	"github.com/spf13/cobra"

	"github.com/hungovercoders/orgconf/internal/config"
	"github.com/hungovercoders/orgconf/internal/source"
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
	root.AddCommand(newInit(), newUse(), newValidate(), newList(), newGet(), newExport(), newDiff())
	return root
}

// addLocalSource is for commands that work on the config being edited, so they
// never fall back to a person's default.
func addLocalSource(c *cobra.Command, spec *string) {
	c.Flags().StringVarP(spec, "source", "s", ".", "config directory, a released "+config.BundleFile+", or github:OWNER/REPO[@VERSION]")
}

// addSource is for commands that query config.
func addSource(c *cobra.Command, spec *string) {
	c.Flags().StringVarP(spec, "source", "s", "", "config directory, a released "+config.BundleFile+", or github:OWNER/REPO[@VERSION]\n"+
		"(default: $"+source.EnvVar+", then this directory, then the one set by 'orgconf use')")
}

// query loads the config that list and get read.
func query(c *cobra.Command, flag string) (*config.Config, error) {
	spec, err := source.Resolve(flag)
	if err != nil {
		return nil, err
	}
	l, err := load(c, spec)
	if err != nil {
		return nil, err
	}
	return l.Config, nil
}

func printJSON(c *cobra.Command, v any) error {
	data, err := config.ToJSON(v)
	if err != nil {
		return err
	}
	_, err = c.OutOrStdout().Write(data)
	return err
}
