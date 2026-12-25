package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

// pagedServer serves total work packages (IDs 1..total) the way OpenProject
// does: offset is a 1-based page number and pageSize is capped at maxPage.
func pagedServer(t *testing.T, total, maxPage int) (c *Client, requests *int) {
	t.Helper()
	requests = new(int)
	ts, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		q := r.URL.Query()
		if q.Get("filters") == "" || q.Get("sortBy") == "" {
			t.Errorf("request %d lost the filters or sort: %s", *requests, r.URL.RawQuery)
		}
		size, _ := strconv.Atoi(q.Get("pageSize"))
		size = min(size, maxPage)
		page := 1
		if o := q.Get("offset"); o != "" {
			page, _ = strconv.Atoi(o)
		}
		var col WPCollection
		col.Total = total
		for id := (page-1)*size + 1; id <= min(page*size, total); id++ {
			col.Embedded.Elements = append(col.Embedded.Elements, WorkPackage{ID: id})
		}
		_ = json.NewEncoder(w).Encode(col)
	})
	t.Cleanup(ts.Close)
	return c, requests
}

// A sprint can hold more tickets than one page. Reading only the first page
// makes every count built on the list wrong without an error.
func TestListWorkPackages_ReadsEveryPageUpToLimit(t *testing.T) {
	cases := []struct {
		name                  string
		total, maxPage, limit int
		want, wantRequests    int
	}{
		{"nothing matches", 0, 1000, 2000, 0, 1},
		{"last page is partial", 450, 1000, 2000, 450, 3},
		{"exactly one page needs no second request", 200, 1000, 2000, 200, 1},
		{"one ticket past the page boundary", 201, 1000, 2000, 201, 2},
		{"exactly two pages", 400, 1000, 2000, 400, 2},
		{"limit cuts inside a page and total still tells", 450, 1000, 250, 250, 2},
		{"limit below one page", 450, 1000, 50, 50, 1},
		{"server caps the page size lower than asked", 250, 100, 2000, 250, 3},
	}
	filters := []Filter{NewFilter("status", "o", "")}
	sortBy := `[["id","asc"]]`
	for _, tc := range cases {
		for scope, list := range map[string]func(*Client) (*WPCollection, error){
			"project": func(c *Client) (*WPCollection, error) {
				return c.ListWorkPackages("demo", filters, sortBy, tc.limit)
			},
			"global": func(c *Client) (*WPCollection, error) {
				return c.ListAllWorkPackages(filters, sortBy, tc.limit)
			},
		} {
			t.Run(tc.name+"/"+scope, func(t *testing.T) {
				c, requests := pagedServer(t, tc.total, tc.maxPage)
				got, err := list(c)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(got.Embedded.Elements) != tc.want || got.Total != tc.total {
					t.Fatalf("got %d items, total %d; want %d of %d",
						len(got.Embedded.Elements), got.Total, tc.want, tc.total)
				}
				for i, wp := range got.Embedded.Elements {
					if wp.ID != i+1 {
						t.Fatalf("item %d has ID %d; a page was skipped or repeated", i, wp.ID)
					}
				}
				if *requests != tc.wantRequests {
					t.Errorf("made %d requests, want %d", *requests, tc.wantRequests)
				}
			})
		}
	}
}

// A ticket added while op is between two pages shifts the list, so the last
// ticket of page 1 comes back on page 2. Counting it twice would inflate totals.
func TestListWorkPackages_DropsTicketRepeatedAcrossPages(t *testing.T) {
	ts, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		var col WPCollection
		col.Total = 202
		first, last := 1, 200
		if r.URL.Query().Get("offset") == "2" {
			first, last = 200, 201
		}
		for id := first; id <= last; id++ {
			col.Embedded.Elements = append(col.Embedded.Elements, WorkPackage{ID: id})
		}
		_ = json.NewEncoder(w).Encode(col)
	})
	defer ts.Close()

	got, err := c.ListWorkPackages("demo", nil, "", 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n := len(got.Embedded.Elements); n != 201 {
		t.Errorf("got %d items, want 201 distinct tickets", n)
	}
}

// Half a list looks like a whole one, so a failed later page must be an error.
func TestListWorkPackages_FailsWhenALaterPageFails(t *testing.T) {
	ts, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") == "2" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var col WPCollection
		col.Total = 300
		for id := 1; id <= 200; id++ {
			col.Embedded.Elements = append(col.Embedded.Elements, WorkPackage{ID: id})
		}
		_ = json.NewEncoder(w).Encode(col)
	})
	defer ts.Close()

	if _, err := c.ListWorkPackages("demo", nil, "", 2000); err == nil {
		t.Fatal("expected an error when page 2 fails, got a partial list")
	}
}
