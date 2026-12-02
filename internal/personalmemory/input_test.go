package personalmemory

import (
	"testing"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func TestNormalizeInputPreservesMetadataPresence(t *testing.T) {
	input := domain.MemoryItemInput{Source: domain.SourceX, CanonicalEvidenceKey: " evidence "}
	omitted, err := NormalizeInput(input)
	if err != nil {
		t.Fatal(err)
	}
	if omitted.TagsProvided || omitted.FacetsProvided || omitted.MediaProvided || omitted.Identity.CanonicalEvidenceKey != "evidence" {
		t.Fatalf("unexpected omitted metadata or identity: %+v", omitted)
	}
	input.Tags = []string{}
	input.Facets = []string{}
	input.Media = []domain.MemoryMediaReference{}
	cleared, err := NormalizeInput(input)
	if err != nil {
		t.Fatal(err)
	}
	if !cleared.TagsProvided || !cleared.FacetsProvided || !cleared.MediaProvided || cleared.Tags == nil || cleared.Facets == nil || cleared.Media == nil {
		t.Fatalf("explicit empty metadata must clear stored values: %+v", cleared)
	}
}
