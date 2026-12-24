package enrichment

import (
	"testing"

	"github.com/justestif/go-jobs/internal/core/domain"
)

func TestCountryEnrichment(t *testing.T) {
	for _, tt := range []struct {
		location, description, want string
	}{
		{"Remote", "Improve usability and run experiments.", ""},
		{"Indianapolis", "Engineer", ""},
		{"Berlin, Germany", "We also have an office in Boston.", "DE"},
		{"London / New York", "Our headquarters are in London.", ""},
		{"", "Based in the U.S.", "US"},
		{"Remote (U.K.)", "", "GB"},
		{"Hybrid", "Offices in Seattle and Paris.", ""},
		{"San Francisco, USA", "Work with our team in Amsterdam.", "US"},
		{"FR", "Travel to Chicago", "FR"},
	} {
		t.Run(tt.location, func(t *testing.T) {
			job := domain.Job{Location: tt.location, Description: tt.description}
			got := applyRules(job, extractFromATS(job)).Country
			if got != tt.want {
				t.Errorf("country = %q, want %q", got, tt.want)
			}
		})
	}
}
