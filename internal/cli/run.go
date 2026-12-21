package cli

import (
	"context"
	"encoding/json"
	"io"

	"github.com/spf13/cobra"

	"github.com/steipete/ordercli/internal/version"
)

func Run(ctx context.Context, args []string) error {
	root := newRoot()
	root.SetArgs(args)
	root.SetContext(ctx)
	return root.Execute()
}

func newRoot() *cobra.Command {
	var cfgPath string

	cmd := &cobra.Command{
		Use:     "ordercli",
		Short:   "multi-provider order CLI",
		Version: version.Version,
	}
	cmd.PersistentFlags().StringVar(&cfgPath, "config", "", "config path (default: OS config dir)")

	st := &state{}
	cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		st.configPath = cfgPath
		return st.load()
	}
	cmd.PersistentPostRunE = func(cmd *cobra.Command, args []string) error {
		return st.save()
	}

	cmd.AddCommand(newFoodoraCmd(st))
	cmd.AddCommand(newDeliverooCmd(st))
	cmd.AddCommand(newGlovoCmd(st))

	return cmd
}

func writeJSON(out io.Writer, value any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
