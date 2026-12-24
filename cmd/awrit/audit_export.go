// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"
)

// exportPage is the largest page the broker returns.
const exportPage = 1000

// auditExportCmd writes the whole audit log for somebody who checks it with
// scripts/check_audit_log.py. It takes no filters: a filtered log has links
// missing and cannot be checked.
var auditExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Write the whole audit log as one JSON document",
	Long: "Write the whole audit log to standard output as one JSON document, so that\n" +
		"somebody else can check it with scripts/check_audit_log.py.\n\n" +
		"If it fails halfway, the exit code is 1 and the output is not a complete\n" +
		"JSON document.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		n, err := exportAudit(c, cmd.OutOrStdout())
		if err != nil {
			return fmt.Errorf("the export is not complete, do not use the output: %w", err)
		}
		_, err = fmt.Fprintf(os.Stderr, "Exported %d events\n", n)
		return err
	},
}

// exportAudit writes every event up to the total of the first page, in the
// shape of one GET /v1/audit/events answer. Events recorded meanwhile, such as
// its own sign-in, do not matter: the log only grows at the end.
//
// It holds one page at a time. The closing brackets are written only after the
// last event, so what a failure leaves behind is not valid JSON. The events are
// copied as the broker sent them; decoding them could change what is checked.
func exportAudit(c *client, out io.Writer) (int, error) {
	w := bufio.NewWriter(out)
	total, written := 0, 0
	for first := true; first || written < total; first = false {
		if !first && time.Now().After(c.signInAgain) {
			c.token = ""
		}
		page, err := c.auditPage(written)
		if err != nil {
			return written, err
		}
		if first {
			total = *page.Total
			if _, err := w.WriteString(`{"events":[`); err != nil {
				return written, err
			}
		}
		want := min(total-written, exportPage)
		// Fewer than asked for, or a shorter log than before: the broker was
		// restarted on other data, or something between here and there cut it.
		if *page.Total < total || len(page.Events) < want {
			return written, fmt.Errorf("the broker returned %d of %d events from position %d, in a log of %d",
				len(page.Events), want, written, *page.Total)
		}
		for _, e := range page.Events[:want] {
			sep := ",\n"
			if written == 0 {
				sep = "\n"
			}
			if _, err := w.WriteString(sep); err != nil {
				return written, err
			}
			if _, err := w.Write(e); err != nil {
				return written, err
			}
			written++
		}
	}
	if _, err := fmt.Fprintf(w, "\n],\"total\":%d,\"offset\":0,\"limit\":%d}\n", total, total); err != nil {
		return written, err
	}
	return written, w.Flush()
}

type auditPage struct {
	Events []json.RawMessage `json:"events"`
	Total  *int              `json:"total"`
	Offset *int              `json:"offset"`
}

// auditPage reads the page that starts at offset.
func (c *client) auditPage(offset int) (*auditPage, error) {
	data, err := c.doGet(fmt.Sprintf("/v1/audit/events?limit=%d&offset=%d", exportPage, offset))
	if err != nil {
		return nil, err
	}
	var page auditPage
	if err := json.Unmarshal(data, &page); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if page.Total == nil || *page.Total < 0 || page.Offset == nil || *page.Offset != offset {
		return nil, fmt.Errorf("the answer is not the page of audit events at position %d", offset)
	}
	return &page, nil
}

func init() {
	auditCmd.AddCommand(auditExportCmd)
}
