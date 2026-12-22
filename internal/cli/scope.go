package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// Inspect each supplied value, including ones overwritten by repeated flags.
// A literal beginning with -- can still be supplied as --name=value.
func validateScope(cmd *cobra.Command, argv, args []string) error {
	for i := 0; i < len(argv); i++ {
		if argv[i] == "--" {
			break
		}
		raw, ok := strings.CutPrefix(argv[i], "--")
		if !ok {
			continue
		}
		name, value, attached := strings.Cut(raw, "=")
		f := cmd.Flag(name)
		if f == nil || f.NoOptDefVal != "" {
			continue
		}
		if !attached {
			i++
			if i == len(argv) || strings.HasPrefix(argv[i], "--") || argv[i] == "-h" {
				return fmt.Errorf("--%s requires a value", name)
			}
			value = argv[i]
		}
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("--%s requires a non-empty value", name)
		}
		if name == "include" {
			for field := range strings.SplitSeq(value, ",") {
				if strings.TrimSpace(field) == "" {
					return fmt.Errorf("--include requires non-empty field names")
				}
			}
		}
	}
	for _, name := range []string{"limit", "page-size", "offset"} {
		if !cmd.Flags().Changed(name) {
			continue
		}
		n, err := cmd.Flags().GetInt(name)
		if err != nil {
			return err
		}
		if name == "offset" {
			if n < 0 {
				return fmt.Errorf("--offset must be nonnegative")
			}
		} else if n <= 0 {
			return fmt.Errorf("--%s must be positive", name)
		}
	}
	if cmd.Flags().Changed("filter-name") {
		names, err := cmd.Flags().GetStringSlice("filter-name")
		if err != nil {
			return err
		}
		if len(names) == 0 {
			return fmt.Errorf("--filter-name requires a name")
		}
		for _, name := range names {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("--filter-name requires a name")
			}
		}
	}
	for _, arg := range args {
		if strings.TrimSpace(arg) == "" {
			return fmt.Errorf("%s requires a non-empty argument", cmd.Use)
		}
	}
	return nil
}
