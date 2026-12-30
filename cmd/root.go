package cmd

import (
	"fmt"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

var rootCmd = &cobra.Command{
	Use:           "sem",
	Short:         "ScaryNet Evidence Manager",
	Long:          "A local-first CLI for managing digital evidence during authorized security work.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(rootCmd.ErrOrStderr(), "error:", err)
		return err
	}
	return nil
}

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version and build information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"ScaryNet Evidence Manager\nVersion: %s\nCommit: %s\nBuild date: %s\n",
				version,
				commit,
				buildDate,
			)
			return err
		},
	})
	rootCmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Initialize the local evidence workspace",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := store.DefaultHome()
			if err != nil {
				return err
			}
			if err := store.Initialize(home); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Workspace initialized: %s\n", home)
			return err
		},
	})
}
