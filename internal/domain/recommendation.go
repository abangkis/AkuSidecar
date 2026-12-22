package domain

const (
	RecommendationCurrent = "current-v1"
	RecommendationNew     = "new-repeated-v1"
)

func ValidRecommendation(version string) bool {
	return version == RecommendationCurrent || version == RecommendationNew
}
