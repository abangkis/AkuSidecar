package xcollector

// AccountResult is the diagnostic projection for a single independent batch.
type AccountResult struct {
	RunID      string         `json:"runId"`
	Outcome    string         `json:"outcome"`
	Reader     string         `json:"readerObservation"`
	Collector  string         `json:"collectorObservation"`
	Navigation HomeNavigation `json:"collectorNavigation"`
}

// HomeNavigation contains only the outcome of the collector's top-level navigation.
type HomeNavigation struct {
	Phase        string `json:"phase"`
	Destination  string `json:"destination,omitempty"`
	BrowserCode  string `json:"browserCode,omitempty"`
	HTTPStatus   int    `json:"httpStatus,omitempty"`
	StatusSource string `json:"statusSource,omitempty"`
}
