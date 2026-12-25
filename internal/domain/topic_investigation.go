package domain

// TopicEvidenceRef carries no reader-supplied content or retention authority.
type TopicEvidenceRef struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Candidate string `json:"candidate,omitempty"`
}
type DiscoveryQuery struct {
	StartupFunding bool               `json:"startupFunding,omitempty"`
	Queries        []string           `json:"queries"`
	Sources        []string           `json:"sources"`
	Seeds          []TopicEvidenceRef `json:"seeds"`
}

type TopicHit struct {
	URL         string           `json:"url,omitempty"`
	PublishedAt *string          `json:"publishedAt,omitempty"`
	Library     bool             `json:"library,omitempty"`
	Ref         TopicEvidenceRef `json:"ref"`
	Title       string           `json:"title"`
	Author      string           `json:"author"`
	Source      Source           `json:"source"`
}
type DiscoveryFollow struct {
	RequestID         string `json:"requestId"`
	ExpectedRevision  int    `json:"expectedRevision"`
	ExpectedUpdatedAt string `json:"expectedUpdatedAt"`
	Description       string `json:"description"`
	IncludeCriteria   string `json:"includeCriteria"`
	ExcludeCriteria   string `json:"excludeCriteria"`
	Notify            bool   `json:"notify"`
}

type TopicInvestigation struct {
	Follow   *DiscoveryFollow   `json:"follow,omitempty"`
	TopicID  string             `json:"topicId"`
	Name     string             `json:"name"`
	Evidence []TopicEvidenceRef `json:"evidence"`
}
