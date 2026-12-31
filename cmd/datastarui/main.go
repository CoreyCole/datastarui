package main

import (
	"context"
	"fmt"
	"io"
	"os"

	copycmd "github.com/coreycole/datastarui/cmd/datastarui/internal/copy"
	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand(context.Background(), os.Stdout, os.Stderr).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand(ctx context.Context, stdout, stderr io.Writer) *cobra.Command {
	opts := &copycmd.Options{}

	cmd := &cobra.Command{
		Use:   "datastarui",
		Short: "Copy DatastarUI component source into consumer apps",
		Long: `Copy DatastarUI component source into a consumer app so it can be customized.

Run it from the app directory. With no flags it reads the module path from the
nearest go.mod, copies into ./ui/dsui, and uses the component source embedded
in this binary. Only github.com/coreycole/datastarui/ds is imported as a Go package.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	cmd.PersistentFlags().StringVar(&opts.SourceRoot, "source", "", "DatastarUI checkout to copy from (default: source embedded in the CLI)")
	cmd.PersistentFlags().StringVar(&opts.TargetRoot, "target", "", "directory that receives the copy (default: ./ui/dsui)")
	cmd.PersistentFlags().StringVar(&opts.TargetModule, "module", "", "consumer Go module path (default: read from go.mod)")
	cmd.PersistentFlags().BoolVar(&opts.Force, "force", false, "overwrite locally customized copied files")

	cmd.AddCommand(
		newCopyCommand(ctx, "add", "Copy components into the app (merges datastarui.lock.json)", opts, copycmd.Add),
		newCopyCommand(ctx, "init", "Copy components into the app (same as add)", opts, copycmd.Add),
		newCopyCommand(ctx, "update", "Refresh installed components, skipping customized files", opts, copycmd.Update),
		newDiffCommand(ctx, opts),
		newDoctorCommand(ctx, opts),
		newListCommand(),
		newShowCommand(),
		newE2ECommand(ctx),
	)
	return cmd
}

func newCopyCommand(ctx context.Context, use, short string, opts *copycmd.Options, run func(context.Context, copycmd.Options) (copycmd.Result, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use + " [components...]",
		Short: short,
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Components = args
			result, err := run(ctx, *opts)
			if err != nil {
				return err
			}
			return printResult(cmd.OutOrStdout(), result)
		},
	}
}

func newDiffCommand(ctx context.Context, opts *copycmd.Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff [components...]",
		Short: "Show copied files that were customized, are missing, or are unmanaged",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Components = args
			result, err := copycmd.Diff(ctx, *opts)
			if err != nil {
				return err
			}
			if err := printResult(cmd.OutOrStdout(), result); err != nil {
				return err
			}
			if result.Patch != "" {
				if _, err := fmt.Fprint(cmd.OutOrStdout(), result.Patch); err != nil {
					return err
				}
			}
			missing := 0
			for _, d := range result.Drift {
				if d.Status == "missing" {
					missing++
				}
			}
			if missing > 0 {
				return fmt.Errorf("%d copied files are missing", missing)
			}
			if opts.Strict && len(result.Drift) > 0 {
				return fmt.Errorf("drift found: %d files", len(result.Drift))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.Patch, "patch", false, "print a unified diff from upstream to each changed local file")
	cmd.Flags().BoolVar(&opts.Strict, "strict", false, "exit non-zero when any copied file was customized")
	return cmd
}

func newDoctorCommand(ctx context.Context, opts *copycmd.Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check copied files, imports, and the theme.css import (customization is allowed)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := copycmd.Doctor(ctx, *opts); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "datastarui doctor: ok")
			return err
		},
	}
	cmd.Flags().BoolVar(&opts.Strict, "strict", false, "also fail when copied files were customized")
	return cmd
}

func printResult(w io.Writer, result copycmd.Result) error {
	if len(result.CopiedFiles) > 0 {
		if _, err := fmt.Fprintf(w, "copied %d files into %s\n", len(result.CopiedFiles), result.TargetRoot); err != nil {
			return err
		}
	}
	for _, skipped := range result.SkippedFiles {
		if _, err := fmt.Fprintf(w, "skipped %s\n", skipped); err != nil {
			return err
		}
	}
	for _, drift := range result.Drift {
		if _, err := fmt.Fprintf(w, "%s %s\n", drift.Status, drift.Path); err != nil {
			return err
		}
	}
	if len(result.Drift) == 0 && result.LockPath != "" && len(result.CopiedFiles) == 0 && len(result.SkippedFiles) == 0 && result.TargetRoot != "" && len(result.Components) == 0 {
		// diff with no drift prints nothing else
	}
	for _, name := range result.Components {
		if name == "utils" || name == "tailwind" {
			continue
		}
		if _, err := fmt.Fprintf(w, "import %s/%s\n", result.ImportPath, name); err != nil {
			return err
		}
	}
	for _, note := range result.Notes {
		if _, err := fmt.Fprintln(w, note); err != nil {
			return err
		}
	}
	if result.LockPath != "" {
		_, err := fmt.Fprintln(w, result.LockPath)
		return err
	}
	return nil
}
