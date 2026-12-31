package main

import (
	"encoding/json"
	"fmt"

	"github.com/coreycole/datastarui/internal/catalog"
	"github.com/coreycole/datastarui/internal/registry"
	"github.com/spf13/cobra"
)

func newListCommand() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List components that can be copied",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := catalog.Build()
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				enc.SetEscapeHTML(false)
				return enc.Encode(c)
			}
			for _, e := range c.Components {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%-15s %s\n", e.Name, e.Description); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the catalog as JSON")
	return cmd
}

func newShowCommand() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Show one component's files, dependencies and usage snippet",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := catalog.Build()
			if err != nil {
				return err
			}
			for _, e := range c.Components {
				if e.Name != args[0] {
					continue
				}
				if asJSON {
					enc := json.NewEncoder(cmd.OutOrStdout())
					enc.SetIndent("", "  ")
					enc.SetEscapeHTML(false)
					return enc.Encode(e)
				}
				w := cmd.OutOrStdout()
				fmt.Fprintf(w, "%s: %s\n", e.Name, e.Description)
				fmt.Fprintf(w, "install: datastarui add %s\n", e.Name)
				fmt.Fprintf(w, "deps: %v\n", e.Deps)
				fmt.Fprintf(w, "files: %v\n", e.Files)
				fmt.Fprintf(w, "usage: %s\n", e.Snippet)
				return nil
			}
			return registry.UnknownComponentError{Name: args[0]}
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the component entry as JSON")
	return cmd
}
