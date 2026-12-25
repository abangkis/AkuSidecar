package domain

// TopicEvidenceRef carries no reader-supplied content or retention authority.
type TopicEvidenceRef struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Candidate string `json:"candidate,omitempty"`
}
type TopicHit struct {
	Ref    TopicEvidenceRef `json:"ref"`
	Title  string           `json:"title"`
	Author string           `json:"author"`
	Source Source           `json:"source"`
}
type TopicInvestigation struct {
	TopicID  string             `json:"topicId"`
	Name     string             `json:"name"`
	Evidence []TopicEvidenceRef `json:"evidence"`
}
