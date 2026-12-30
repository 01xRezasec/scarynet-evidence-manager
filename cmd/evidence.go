package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	evidenceCmd := &cobra.Command{Use: "evidence", Short: "Import, list, and verify digital evidence"}
	addCmd := &cobra.Command{
		Use: "add", Short: "Import a file into a case using content-addressed storage",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			caseID, _ := cmd.Flags().GetString("case")
			if caseID == "" {
				return fmt.Errorf("--case is required")
			}
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			e, err := m.ImportEvidence(caseID, args[0])
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Evidence imported\nID: %s\nCase: %s\nName: %s\nSHA-256: %s\nSize: %d bytes\n", e.ID, e.CaseID, e.OriginalName, e.SHA256, e.SizeBytes)
			return err
		},
	}
	addCmd.Flags().String("case", "", "Target case ID")
	_ = addCmd.MarkFlagRequired("case")
	listCmd := &cobra.Command{
		Use: "list", Short: "List evidence in a case", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			caseID, _ := cmd.Flags().GetString("case")
			if caseID == "" {
				return fmt.Errorf("--case is required")
			}
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			items, err := m.ListEvidence(caseID)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "No evidence found for this case.")
				return err
			}
			for _, e := range items {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s  %s  %d bytes  SHA-256 %s\n", e.ID, e.OriginalName, e.SizeBytes, e.SHA256); err != nil {
					return err
				}
			}
			return nil
		},
	}
	listCmd.Flags().String("case", "", "Case ID")
	_ = listCmd.MarkFlagRequired("case")
	verifyCmd := &cobra.Command{
		Use: "verify EVIDENCE_ID", Short: "Recalculate SHA-256 and verify stored evidence",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			e, ok, err := m.VerifyEvidence(args[0])
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("INTEGRITY FAILURE: %s", e.ID)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "PASS: %s\nSHA-256: %s\nSize: %d bytes\n", e.ID, e.SHA256, e.SizeBytes)
			return err
		},
	}
	evidenceCmd.AddCommand(addCmd, listCmd, verifyCmd)
	exportCmd := &cobra.Command{
		Use: "export EVIDENCE_ID DESTINATION",
		Short: "Verify and export an evidence object without overwriting files",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			destination, err := m.ExportEvidence(args[0], args[1])
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Evidence exported and verified\nID: %s\nDestination: %s\n", args[0], destination)
			return err
		},
	}
	evidenceCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(evidenceCmd)

	auditCmd := &cobra.Command{
		Use:   "audit",
		Short: "Inspect and verify the append-only audit event log",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			count, err := m.VerifyAudit()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "PASS: verified %d audit events\n", count)
			return err
		},
	}
	auditListCmd := &cobra.Command{
		Use:   "list",
		Short: "List recorded audit and chain-of-custody events",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			events, err := m.ListAudit()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(events) == 0 {
				_, err := fmt.Fprintln(out, "No audit events found.")
				return err
			}
			for _, event := range events {
				if _, err := fmt.Fprintf(
					out,
					"#%d %s\n  Event ID: %s\n  Subject: %s\n  Actor: %s\n  Occurred: %s\n  Payload: %s\n  SHA-256: %s\n",
					event.Sequence,
					event.EventType,
					event.EventID,
					event.SubjectID,
					event.Actor,
					event.OccurredAt,
					event.Payload,
					event.Hash,
				); err != nil {
					return err
				}
			}
			return nil
		},
	}
	auditCmd.AddCommand(auditListCmd)
	rootCmd.AddCommand(auditCmd)
}
