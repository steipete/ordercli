package cli

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/steipete/ordercli/internal/deliveroo"
)

func newDeliverooHistoryCmd(st *state) *cobra.Command {
	var opts deliverooHistoryOptions

	cmd := &cobra.Command{
		Use:   "history",
		Short: "List past orders (requires DELIVEROO_BEARER_TOKEN)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return opts.run(cmd, st)
		},
	}

	cmd.Flags().StringVar(&opts.market, "market", "", "market (default: config market)")
	cmd.Flags().StringVar(&opts.baseURL, "base-url", "", "API base url (default: config base_url or derived from market)")
	cmd.Flags().StringVar(&opts.bearerToken, "bearer-token", "", "bearer token (or set DELIVEROO_BEARER_TOKEN)")
	cmd.Flags().StringVar(&opts.cookie, "cookie", "", "cookie header (or set DELIVEROO_COOKIE)")
	cmd.Flags().IntVar(&opts.offset, "offset", 0, "paging offset")
	cmd.Flags().IntVar(&opts.limit, "limit", 10, "paging limit")
	cmd.Flags().BoolVar(&opts.includeUgc, "include-ugc", false, "include UGC in response")
	cmd.Flags().StringVar(&opts.state, "state", "", "state filter (provider-specific)")
	cmd.Flags().BoolVar(&opts.asJSON, "json", false, "print raw JSON")
	return cmd
}

type deliverooHistoryOptions struct {
	market, baseURL, bearerToken, cookie, state string
	offset, limit                               int
	includeUgc, asJSON                          bool
}

func (opts deliverooHistoryOptions) run(cmd *cobra.Command, st *state) error {
	cfg := st.deliveroo()

	token := cmp.Or(strings.TrimSpace(opts.bearerToken), strings.TrimSpace(os.Getenv("DELIVEROO_BEARER_TOKEN")))
	if token == "" {
		return errors.New("missing bearer token (set DELIVEROO_BEARER_TOKEN or pass --bearer-token)")
	}
	cl, err := deliveroo.NewClient(deliveroo.ClientOptions{
		BaseURL:     cmp.Or(strings.TrimSpace(opts.baseURL), cfg.BaseURL),
		Market:      cmp.Or(strings.TrimSpace(opts.market), cfg.Market),
		BearerToken: token,
		Cookie:      cmp.Or(strings.TrimSpace(opts.cookie), os.Getenv("DELIVEROO_COOKIE")),
	})
	if err != nil {
		return err
	}

	resp, err := cl.OrderHistory(cmd.Context(), deliveroo.OrderHistoryParams{
		Offset:     opts.offset,
		Limit:      opts.limit,
		IncludeUgc: opts.includeUgc,
		State:      strings.TrimSpace(opts.state),
	})
	if err != nil {
		return err
	}

	if opts.asJSON {
		return writeJSON(cmd.OutOrStdout(), resp)
	}

	out := cmd.OutOrStdout()
	if len(resp.Orders) == 0 {
		fmt.Fprintln(out, "no orders")
		return nil
	}
	for _, o := range resp.Orders {
		fmt.Fprintln(out, o.Summary())
	}
	return nil
}

func newDeliverooOrdersCmd(st *state) *cobra.Command {
	var interval time.Duration
	var once bool
	var browser string
	var statusURL string
	var asJSON bool

	cmd := &cobra.Command{
		Use:     "orders",
		Aliases: []string{"active"},
		Short:   "List active orders",
		RunE: func(cmd *cobra.Command, args []string) error {
			runOnce := func() error {
				if strings.TrimSpace(os.Getenv("DELIVEROO_BEARER_TOKEN")) != "" {
					return (deliverooHistoryOptions{state: "active", asJSON: asJSON}).run(cmd, st)
				}

				targetURL := strings.TrimSpace(statusURL)
				if targetURL == "" {
					u, err := deliverooResolveLatestStatusURL(cmd.Context(), browser)
					if err != nil {
						return err
					}
					targetURL = u
				}

				status, err := deliverooFetchPublicStatus(cmd.Context(), targetURL, 2*time.Minute)
				if err != nil {
					return err
				}

				if asJSON {
					return writeJSON(cmd.OutOrStdout(), status)
				}

				fmt.Fprintln(cmd.OutOrStdout(), status.DetailsString())
				return nil
			}

			if interval < 0 {
				return fmt.Errorf("--interval must be nonnegative")
			}
			if interval == 0 || once {
				return runOnce()
			}

			for {
				if err := runOnce(); err != nil {
					return err
				}
				time.Sleep(interval)
			}
		},
	}

	cmd.Flags().DurationVar(&interval, "interval", 0, "poll interval (default: once)")
	cmd.Flags().BoolVar(&once, "once", false, "fetch once (default)")
	cmd.Flags().StringVar(&browser, "browser", "auto", "browser history to inspect when no bearer token is set (auto, atlas, chrome)")
	cmd.Flags().StringVar(&statusURL, "status-url", "", "explicit Deliveroo status/share URL")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print raw JSON")
	return cmd
}
