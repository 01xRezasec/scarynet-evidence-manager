package cmd

import (
	"fmt"
	"os"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
	"github.com/spf13/cobra"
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
		fmt.Fprintln(os.Stderr, "error:", err)
		return err
	}
	return nil
}

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("ScaryNet Evidence Manager (development build)")
		},
	})
	rootCmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Initialize the local evidence workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := store.DefaultHome()
			if err != nil {
				return err
			}
			if err := store.Initialize(home); err != nil {
				return err
			}
			fmt.Printf("Workspace initialized: %s\n", home)
			return nil
		},
	})
}
