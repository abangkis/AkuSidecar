package workerassets

import _ "embed"

//go:embed shared/navigation-catalog.json
var navigationCatalog string

// NavigationCatalog returns the vocabulary used by the packaged navigation observer.
func NavigationCatalog() string { return navigationCatalog }
