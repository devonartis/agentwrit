// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Command awrit revoke subcommand — revokes tokens at various granularity levels.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// revokeLevel holds the --level flag value for the revoke command.
var revokeLevel string

// revokeTarget holds the --target flag value for the revoke command.
var revokeTarget string

// revokeApp holds the --app flag value for the revoke command.
var revokeApp string

// revokeCmd revokes broker tokens at a specified granularity level.
// Supported levels: token (by JTI), agent (by SPIFFE ID, with what it handed on), task (by app and task ID),
// chain (the given agent's own token and every token handed down from it).
var revokeCmd = &cobra.Command{
	Use:   "revoke",
	Short: "Revoke tokens (token, agent, task, or chain level)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if revokeLevel == "" || revokeTarget == "" {
			return fmt.Errorf("--level and --target are required")
		}
		// Apps pick their own task names, so the name alone does not say whose
		// task it is (ADR 031). The broker checks both again.
		if revokeLevel == "task" && revokeApp == "" {
			return fmt.Errorf("--app is required with --level task: name the app whose task to revoke (awrit app list shows the IDs)")
		}
		if revokeLevel != "task" && revokeApp != "" {
			return fmt.Errorf("--app is only for --level task; remove it to revoke at this level")
		}
		c, err := newClient()
		if err != nil {
			return err
		}
		payload := map[string]string{"level": revokeLevel, "target": revokeTarget}
		if revokeApp != "" {
			payload["app_id"] = revokeApp
		}
		data, err := c.doPost("/v1/revoke", payload)
		if err != nil {
			return err
		}
		if jsonOutput {
			printJSON(data)
			return nil
		}

		var resp struct {
			Revoked bool   `json:"revoked"`
			Level   string `json:"level"`
			Target  string `json:"target"`
			AppID   string `json:"app_id"`
			Count   int    `json:"count"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}

		headers := []string{"REVOKED", "LEVEL", "TARGET"}
		row := []string{fmt.Sprintf("%v", resp.Revoked), resp.Level, resp.Target}
		if revokeLevel == "task" {
			// The app the broker named, not the flag: an older broker ignores
			// app_id and stops the task in every app, and then this is empty.
			headers, row = append(headers, "APP"), append(row, resp.AppID)
		}
		printTable(append(headers, "COUNT"), [][]string{append(row, fmt.Sprintf("%d", resp.Count))})
		// An operator in a hurry may pick token and think everything stopped
		// (ADR 032). On stderr like awrit's other notes, so stdout holds only
		// the result; a --json run has already returned.
		if revokeLevel == "token" {
			fmt.Fprintln(os.Stderr, "Only this one token was stopped. Tokens handed on from it keep working. "+
				"To stop an agent and everything it handed on, use --level agent.")
		}
		return nil
	},
}

func init() {
	revokeCmd.Flags().StringVar(&revokeLevel, "level", "", "revocation level: token|agent|task|chain (required)")
	revokeCmd.Flags().StringVar(&revokeTarget, "target", "", "revocation target (required)")
	revokeCmd.Flags().StringVar(&revokeApp, "app", "", "app ID whose task to revoke (required with --level task, not used with the others)")
	rootCmd.AddCommand(revokeCmd)
}
