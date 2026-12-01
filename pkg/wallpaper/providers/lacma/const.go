package lacma

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "LACMA"

	// WebBaseURL is the collections website.
	WebBaseURL = "https://collections.lacma.org/"

	// LicenseURL is the museum's terms of use, which let public-domain images marked for
	// download be used without restriction.
	LicenseURL = "https://www.lacma.org/about/contact-us/terms-use"

	// ImageHost is where the image files live; image_url values in the collection file are
	// "<ImageHost><id>/<id>-<n>-desktop.jpg", 4096 px on the long edge.
	ImageHost = "https://collections-images.lacma.org/images/"

	// ObjectURL is the start of a work's page on the collections website.
	ObjectURL = "https://collections.lacma.org/object/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "lacma_highlights"

	// pageSize is how many works one FetchImages call returns.
	pageSize = 10
)
