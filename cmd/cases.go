package cmd

import (
	"fmt"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/manager"
	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
	"github.com/spf13/cobra"
)

func openManager() (*manager.Manager, error) {
	home, err := store.DefaultHome()
	if err != nil {
		return nil, err
	}
	return manager.Open(home)
}

func init() {
	caseCmd := &cobra.Command{Use: "case", Short: "Manage investigation and assessment cases"}
	caseCreateCmd := &cobra.Command{
		Use: "create", Short: "Create a case",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			title, _ := cmd.Flags().GetString("title")
			notes, _ := cmd.Flags().GetString("notes")
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			c, err := m.CreateCase(title, notes)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Case created\nID: %s\nTitle: %s\nStatus: %s\n", c.ID, c.Title, c.Status)
			return err
		},
	}
	caseCreateCmd.Flags().String("title", "", "Human-readable case title")
	caseCreateCmd.Flags().String("notes", "", "Optional case notes")
	_ = caseCreateCmd.MarkFlagRequired("title")
	caseListCmd := &cobra.Command{
		Use: "list", Short: "List cases", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			cases, err := m.ListCases()
			if err != nil {
				return err
			}
			if len(cases) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "No cases found.")
				return err
			}
			for _, c := range cases {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s  [%s]  %s  (%s)\n", c.ID, c.Status, c.Title, c.CreatedAt); err != nil {
					return err
				}
			}
			return nil
		},
	}
	caseCmd.AddCommand(caseCreateCmd, caseListCmd)
	rootCmd.AddCommand(caseCmd)
}
