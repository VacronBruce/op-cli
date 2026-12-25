package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/chenhuijun/op-cli/pkg/api"
)

// maxListItems is the safety cap on one full listing, far above a real sprint
// so that only a runaway query reaches it.
const maxListItems = 2000

// listFull reads every matching work package of a project, and warns when the
// safety cap cut the list. Commands that print counts or promise a whole list
// use it.
func listFull(project string, filters []api.Filter, sortBy string) (*api.WPCollection, error) {
	result, err := client.ListWorkPackages(project, filters, sortBy, maxListItems)
	if err != nil {
		return nil, fmt.Errorf("listing work packages: %w", err)
	}
	warnTruncated(result.Total, len(result.Embedded.Elements))
	return result, nil
}

// warnTruncated tells the user when the API matched more items than were
// read — a count header above a shorter table silently lies otherwise.
func warnTruncated(total, shown int) {
	if total > shown {
		fmt.Fprintf(os.Stderr, "warning: %d items matched; only the first %d were read\n", total, shown)
	}
}

// parseWorkPackageID parses a work-package ID argument with the shared
// "invalid work package ID" error every command reports.
func parseWorkPackageID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return 0, fmt.Errorf("invalid work package ID: %s", arg)
	}
	return id, nil
}

// activeSprintFilter resolves the project's active sprint and returns it with
// its work-package version filter.
func activeSprintFilter(project string) (*api.Version, api.Filter, error) {
	version, err := client.FindActiveSprint(project)
	return sprintVersionFilter(version, project, err)
}

// namedSprintFilter resolves a sprint by name (active sprint when empty) and
// returns it with its work-package version filter.
func namedSprintFilter(project, name string) (*api.Version, api.Filter, error) {
	version, err := client.ResolveVersion(project, name)
	return sprintVersionFilter(version, project, err)
}

func sprintVersionFilter(version *api.Version, project string, err error) (*api.Version, api.Filter, error) {
	if err != nil {
		return nil, nil, err
	}
	vf, err := api.VersionFilter(version, project)
	if err != nil {
		return nil, nil, err
	}
	return version, vf, nil
}
