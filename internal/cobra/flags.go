package cobra

import (
	"fmt"
	"gitfame/internal/git"
	"gitfame/internal/output"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	repository   string
	revision     string
	orderBy      string
	useCommitter bool
	format       string
	extensions   []string
	languages    []string
	exclude      []string
	restrictTo   []string
)

var rootCmd = &cobra.Command{
	Use:   "gitfame",
	Short: "Git repository statistics",
	Run:   cobraRun,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&repository, "repository", ".", "path to Git repository")
	rootCmd.Flags().StringVar(&revision, "revision", "HEAD", "commit pointer")
	rootCmd.Flags().StringVar(&orderBy, "order-by", "lines", "results sorting key")
	rootCmd.Flags().BoolVar(&useCommitter, "use-committer", false, "replacements in the author's calculations for the committer")
	rootCmd.Flags().StringVar(&format, "format", "tabular", "output format")
	rootCmd.Flags().StringSliceVar(&extensions, "extensions", []string{}, "list of extensions")
	rootCmd.Flags().StringSliceVar(&languages, "languages", []string{}, "list of languages")
	rootCmd.Flags().StringSliceVar(&exclude, "exclude", []string{}, "a set of Glob patterns that exclude files from the calculation")
	rootCmd.Flags().StringSliceVar(&restrictTo, "restrict-to", []string{}, "a set of Glob patterns that excludes all files that do not match any of the patterns in the set")
}

func cobraRun(cmd *cobra.Command, args []string) {
	gtFlags := git.TreeFlags{
		Repository:   repository,
		Revision:     revision,
		OrderBy:      orderBy,
		UseCommitter: useCommitter,
		Extensions:   extensions,
		Languages:    languages,
		Exclude:      exclude,
		RestrictTo:   restrictTo,
	}

	format = strings.ToLower(format)
	switch format {
	case "tabular":
		output.Tabular(gtFlags)
	case "csv":
		output.CSV(gtFlags)
	case "json":
		output.JSON(gtFlags)
	case "json-lines":
		output.JSONLine(gtFlags)
	default:
		fmt.Printf("bad format: %s\n", format)
		os.Exit(1)
	}
}
