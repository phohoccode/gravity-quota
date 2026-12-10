package main

import (
	"fmt"
	"github.com/spf13/cobra"
	"gravityquota/internal/profiles"
)

func closeHistory(cmd *cobra.Command, svc profiles.Service) {
	if err := svc.CloseHistory(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "History degraded: pending writes did not finish before shutdown.")
		return
	}
	if svc.History != nil {
		h := svc.History.Health()
		if h.Missed > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "History degraded: %d observation(s) missed. Live quota output is unaffected.\n", h.Missed)
		}
	}
}
