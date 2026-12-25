package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/chenhuijun/op-cli/internal/testutil"
	"github.com/chenhuijun/op-cli/pkg/api"
	"github.com/spf13/cobra"
)

// serveSprint points the commands at a fake OpenProject whose project "demo"
// has one open sprint of total tickets, 1 point each. The last ticket is
// Blocked and the one before it Done, so a command that stops early misses both.
func serveSprint(t *testing.T, total int) {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/users/me") {
			fmt.Fprint(w, `{"id":7,"name":"Alice Example"}`)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/versions") {
			fmt.Fprint(w, `{"total":1,"_embedded":{"elements":[{"id":9,"name":"Demo_2026_01/05","status":"open",
				"_links":{"self":{"href":"/api/v3/versions/9"},"definingProject":{"href":"/api/v3/projects/1"}}}]}}`)
			return
		}
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		size = min(size, 1000)
		page := 1
		if o := r.URL.Query().Get("offset"); o != "" {
			page, _ = strconv.Atoi(o)
		}
		var col api.WPCollection
		col.Total = total
		for id := (page-1)*size + 1; id <= min(page*size, total); id++ {
			points := 1
			wp := api.WorkPackage{ID: id, Subject: fmt.Sprintf("Ticket %d", id), StoryPoints: &points}
			wp.Links.Assignee.Title = "Alice Example"
			wp.Links.Status.Title = "New"
			switch id {
			case total:
				wp.Links.Status.Title = "Blocked"
			case total - 1:
				wp.Links.Status.Title = "Done"
			}
			col.Embedded.Elements = append(col.Embedded.Elements, wp)
		}
		_ = json.NewEncoder(w).Encode(col)
	}))
	t.Cleanup(ts.Close)
	SetClient(api.NewClient(ts.URL, "key", "demo"))
}

var fullListCommands = []struct {
	name string
	cmd  *cobra.Command
	run  func(*cobra.Command, []string) error
	want []string // for a sprint of 450 tickets
}{
	{"board", boardCmd, runBoard, []string{"1/450 items done", "1/450 points", "#450"}},
	{"sprint progress", sprintProgressCmd, runSprintProgress, []string{"1/450 done, 1 in progress", "1/450 (0%)"}},
	{"sprint close", sprintCloseCmd, runSprintClose, []string{"Completed (1)", "carry over (449)", "#450"}},
	{"blocked", blockedCmd, runBlocked, []string{"(1):", "Ticket 450"}},
	{"my", myCmd, runMy, []string{"My items (450)", "Ticket 450"}},
	{"my team", myTeamCmd, runMyTeam, []string{"Ticket 450"}},
	{"backlog", backlogCmd, runBacklog, []string{"Backlog (450 items)", "Ticket 450"}},
	{"report", reportCmd, runReport, []string{"1/450 points", "Ticket 450"}},
	{"overview", overviewCmd, runOverview, []string{"— 450 open"}},
}

// These commands print counts or promise the whole list. Teams plan
// from them, so a sprint larger than one page must be read to the end.
func TestFullListCommands_ReadPastTheFirstPage(t *testing.T) {
	for _, tc := range fullListCommands {
		t.Run(tc.name, func(t *testing.T) {
			serveSprint(t, 450)
			out, errOut := runCaptured(t, tc.cmd, tc.run)
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("missing %q in output ending:\n%s", want, out[max(0, len(out)-400):])
				}
			}
			if errOut != "" {
				t.Errorf("a complete list must not warn, got %q", errOut)
			}
		})
	}
}

// Past the safety cap the numbers are incomplete, and only a warning tells.
func TestFullListCommands_WarnAtTheSafetyCap(t *testing.T) {
	for _, tc := range fullListCommands {
		t.Run(tc.name, func(t *testing.T) {
			serveSprint(t, maxListItems+1)
			out, errOut := runCaptured(t, tc.cmd, tc.run)
			if tc.name == "overview" {
				errOut = out // overview prints its note under the summary
			}
			if !strings.Contains(errOut, strconv.Itoa(maxListItems+1)) || !strings.Contains(errOut, strconv.Itoa(maxListItems)) {
				t.Errorf("expected a warning with both counts, got %q", errOut)
			}
		})
	}
}

func runCaptured(t *testing.T, cmd *cobra.Command, run func(*cobra.Command, []string) error) (out, errOut string) {
	t.Helper()
	out = testutil.CaptureStdout(func() {
		errOut = testutil.CaptureStderr(func() {
			if err := run(cmd, nil); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	})
	return out, errOut
}
