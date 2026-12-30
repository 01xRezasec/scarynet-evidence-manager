package cmd

import (
	"fmt"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/manager"
	"github.com/spf13/cobra"
)

func init() {
	custodyCmd := &cobra.Command{
		Use:   "custody",
		Short: "Record chain-of-custody events",
	}
	recordCmd := &cobra.Command{
		Use:   "record",
		Short: "Record a custody action for an evidence item",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			evidenceID, _ := cmd.Flags().GetString("evidence")
			action, _ := cmd.Flags().GetString("action")
			note, _ := cmd.Flags().GetString("note")
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			if err := m.RecordCustody(evidenceID, action, note); err != nil {
				return err
			}
			fmt.Printf("Custody event recorded for evidence %s (%s).\n", evidenceID, action)
			return nil
		},
	}
	recordCmd.Flags().String("evidence", "", "Evidence ID")
	recordCmd.Flags().String("action", "", "Custody action, such as transferred or received")
	recordCmd.Flags().String("note", "", "Optional custody note")
	_ = recordCmd.MarkFlagRequired("evidence")
	_ = recordCmd.MarkFlagRequired("action")
	custodyCmd.AddCommand(recordCmd)
	rootCmd.AddCommand(custodyCmd)
}
