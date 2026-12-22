package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"github.com/steipete/ordercli/internal/version"
)

func Run(ctx context.Context, args []string) error {
	root := newRoot(args)
	root.SetContext(ctx)
	return root.Execute()
}

func newRoot(argv []string) *cobra.Command {
	var cfgPath string

	cmd := &cobra.Command{
		Use:     "ordercli",
		Short:   "multi-provider order CLI",
		Version: version.Version,
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.SetArgs(slices.Clone(argv))
	cmd.PersistentFlags().StringVar(&cfgPath, "config", "", "config path (default: OS config dir)")

	st := &state{}
	cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		// Cobra asks for completions with an empty final word after a space.
		if cmd.Name() == cobra.ShellCompRequestCmd {
			return nil
		}
		if err := validateScope(cmd, argv, args); err != nil {
			return err
		}
		if !cmd.HasParent() {
			if cmd.Flags().Changed("config") {
				return errors.New("expected a command after --config PATH")
			}
			return nil
		}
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
