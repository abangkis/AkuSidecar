package domain

// TopicEvidenceRef carries no reader-supplied content or retention authority.
type TopicEvidenceRef struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Candidate string `json:"candidate,omitempty"`
}
type DiscoveryQuery struct {
	Queries []string           `json:"queries"`
	Sources []string           `json:"sources"`
	Seeds   []TopicEvidenceRef `json:"seeds"`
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
type TopicInvestigation struct {
	TopicID  string             `json:"topicId"`
	Name     string             `json:"name"`
	Evidence []TopicEvidenceRef `json:"evidence"`
}
