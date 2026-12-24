package pages

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// htmx swaps the panel by its id, so every state, on the full page or alone,
// must render exactly one of it.
func TestProposalPanelStates(t *testing.T) {
	const errMsg = "Please enter a valid email address."
	tests := []struct {
		name              string
		component         templ.Component
		wantErr, wantForm bool
	}{
		{"page", Proposal("", ""), false, true},
		{"page with error", Proposal("", errMsg), true, true},
		{"page after success", Proposal("success", ""), false, false},
		{"panel with error", ProposalResult("", errMsg), true, true},
		{"panel after success", ProposalSuccess(), false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sb strings.Builder
			require.NoError(t, tt.component.Render(context.Background(), &sb))
			body := sb.String()
			count := func(cond bool) int {
				if cond {
					return 1
				}
				return 0
			}
			assert.Equal(t, 1, strings.Count(body, `id="proposal-result"`))
			assert.Equal(t, count(tt.wantErr), strings.Count(body, errMsg), "the error shows once")
			assert.Equal(t, count(tt.wantForm), strings.Count(body, `hx-post="/proposal"`))
			assert.Equal(t, count(!tt.wantForm), strings.Count(body, "Proposal request received"))
		})
	}
}
