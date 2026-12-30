package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	storageCmd := &cobra.Command{Use: "storage", Short: "Inspect and reconcile local evidence storage"}
	checkCmd := &cobra.Command{
		Use:   "check",
		Short: "Read-only check of evidence objects, database references, and staging files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := openManager()
			if err != nil {
				return err
			}
			defer m.Close()
			r, err := m.CheckStorage()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if _, err := fmt.Fprintf(out, "Referenced objects: %d\nVerified objects: %d\n", r.ReferencedObjects, r.VerifiedObjects); err != nil {
				return err
			}
			printItems := func(label string, items []string) error {
				if _, err := fmt.Fprintf(out, "%s: %d\n", label, len(items)); err != nil {
					return err
				}
				for _, item := range items {
					if _, err := fmt.Fprintf(out, "  - %s\n", item); err != nil {
						return err
					}
				}
				return nil
			}
			if err := printItems("Orphaned objects (valid, unreferenced)", r.OrphanedObjects); err != nil {
				return err
			}
			if err := printItems("Corrupt objects or path mismatches", r.CorruptObjects); err != nil {
				return err
			}
			if err := printItems("Missing referenced objects", r.MissingObjects); err != nil {
				return err
			}
			if err := printItems("Staging files requiring review", r.StagingFiles); err != nil {
				return err
			}
			if len(r.CorruptObjects)+len(r.MissingObjects) > 0 {
				return fmt.Errorf("storage integrity problems detected; no files were changed")
			}
			return nil
		},
	}
	storageCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(storageCmd)
}
