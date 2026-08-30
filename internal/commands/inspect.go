package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"zbwrap/internal/services"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"
)

var (
	inspectRepo         string
	inspectNonEncrypted bool
	inspectPasswordFile string
	inspectJSON         bool
)

var inspectCmd = &cobra.Command{
	Use:   "inspect [backups-dir]",
	Short: "Inventory backups by listed bundle files",
	Long: `Walks a backups directory tree, runs zbackup inspect deep on each .zbk file,
and reports distinct listed bundle files plus the top 10 backups by bundle data size.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		backupsDir := args[0]

		opts := services.InspectOpts{
			NonEncrypted: inspectNonEncrypted,
			PasswordFile: inspectPasswordFile,
		}

		inspector := services.NewTreeInspector()
		report, err := inspector.InspectTree(backupsDir, inspectRepo, "zbackup", opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error inspecting backups: %v\n", err)
			os.Exit(1)
		}

		if inspectJSON {
			output, err := json.MarshalIndent(report, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(string(output))
			return
		}

		printInventory(report)
	},
}

func printInventory(report *services.InventoryReport) {
	fmt.Println("Inventory:")
	fmt.Printf("- Total backups: %d\n", report.TotalBackups)
	fmt.Printf("- Total chunks: %d\n", report.TotalChunks)
	fmt.Printf("- Total chunks data size: %s\n", humanize.Bytes(uint64(report.TotalChunksDataBytes)))
	fmt.Println("- Top 10 files by chunks data size:")
	for _, f := range report.TopFiles {
		fmt.Printf("  - %s: %s\n", f.Path, humanize.Bytes(uint64(f.SizeBytes)))
	}
}

func init() {
	rootCmd.AddCommand(inspectCmd)
	inspectCmd.Flags().StringVarP(&inspectRepo, "repo", "r", "", "zbackup repository root (auto-detected if omitted)")
	inspectCmd.Flags().BoolVar(&inspectNonEncrypted, "non-encrypted", false, "pass --non-encrypted to zbackup inspect")
	inspectCmd.Flags().StringVar(&inspectPasswordFile, "password-file", "", "pass --password-file to zbackup inspect")
	inspectCmd.Flags().BoolVarP(&inspectJSON, "json", "j", false, "Output in JSON format")
}
