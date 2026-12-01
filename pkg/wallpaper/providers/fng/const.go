package fng

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "FinnishNationalGallery"

	// WebBaseURL is the collections website.
	WebBaseURL = "https://kokoelma.kansallisgalleria.fi/en"

	// LicenseURL is the gallery's page on its images: the CC0 release and how it asks to be
	// credited.
	LicenseURL = "https://kansallisgalleria.fi/en/photographic-service/"

	// ImageHost is where the image files live; image_url values in the collection file are full
	// addresses under it, "<ImageHost><width>/<image id>.jpg".
	ImageHost = "https://kokoelma.kansallisgalleria.fi/media-assets/1/jpg/"

	// ObjectURL is the start of a work's page on the collections website.
	ObjectURL = "https://kokoelma.kansallisgalleria.fi/en/object/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "fng_golden_age"

	// pageSize is how many works one FetchImages call returns.
	pageSize = 10
)
