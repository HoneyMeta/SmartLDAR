//go:build !pro

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const proEdition = false

// wantUnitTypes: the open edition has one unit template (generic/cdu).
const wantUnitTypes = 1

// draftSource is the source of the change sets of the three examples.
const draftSource = "human"

// draftCS writes the change set of an example by hand (the open edition has no customization
// assistant) and runs its trial, giving the same shape as the assistant's answer.
func draftCS(t *testing.T, c *client, request string) map[string]any {
	t.Helper()
	for k, v := range extOps {
		if !strings.Contains(request, k) {
			continue
		}
		var d map[string]any
		if err := json.Unmarshal([]byte(v), &d); err != nil {
			t.Fatal(err)
		}
		id := str(c.do("POST", "/api/ext/changesets", d, 200), "id")
		tr := c.do("POST", "/api/ext/changesets/"+id+"/trial", nil, 200)
		return map[string]any{"changeset": c.do("GET", "/api/ext/changesets/"+id, nil, 200), "trial": tr, "rounds": 1.0}
	}
	t.Fatalf("no example for %q", request)
	return nil
}

func extFeedbackRound(t *testing.T, A *client) {}
