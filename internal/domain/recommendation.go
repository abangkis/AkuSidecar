package domain

const (
	// Deprecated: retain Current for explicit rollback and historical sessions.
	RecommendationCurrent = "current-v1"
	RecommendationNew     = "new-repeated-v1"
)

func ValidRecommendation(version string) bool {
	return version == RecommendationCurrent || version == RecommendationNew
}
