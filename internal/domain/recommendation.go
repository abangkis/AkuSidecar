package domain

const (
	// Current can identify a historical session, never a new choice.
	RecommendationCurrent       = "current-v1"
	RecommendationNew           = "new-repeated-v1"
	RecommendationPersonalValue = "personal-value-v1"
)

// ModernRecommendation identifies policies sharing the same host protections.
// This is not authorization to select either policy.
func ModernRecommendation(version string) bool {
	return version == RecommendationNew || version == RecommendationPersonalValue
}
