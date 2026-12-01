package getty

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Getty takes no user collections, so it claims no address handed to the Add dialog (/add);
// claiming every address took it away from the source it was meant for (upstream Spice 2.8.0,
// docs/upstream-spice-2.8.md §3.4).
func TestParseURLClaimsNoAddress(t *testing.T) {
	p := &Provider{}
	for _, u := range []string{"https://www.pexels.com/collections/abc-123/", "https://www.getty.edu/art/collection/object/103RBN"} {
		_, err := p.ParseURL(u)
		assert.Error(t, err, u)
	}
}
