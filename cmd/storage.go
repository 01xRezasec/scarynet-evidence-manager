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
			fmt.Printf("Referenced objects: %d\nVerified objects: %d\n", r.ReferencedObjects, r.VerifiedObjects)
			printItems := func(label string, items []string) {
				fmt.Printf("%s: %d\n", label, len(items))
				for _, item := range items {
					fmt.Printf("  - %s\n", item)
				}
			}
			printItems("Orphaned objects (valid, unreferenced)", r.OrphanedObjects)
			printItems("Corrupt objects or path mismatches", r.CorruptObjects)
			printItems("Missing referenced objects", r.MissingObjects)
			printItems("Staging files requiring review", r.StagingFiles)
			if len(r.CorruptObjects)+len(r.MissingObjects) > 0 {
				return fmt.Errorf("storage integrity problems detected; no files were changed")
			}
			return nil
		},
	}
	storageCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(storageCmd)
}
