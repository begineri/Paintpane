package nasjonalmuseet

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "Nasjonalmuseet"

	// WebBaseURL is the museum's collection website.
	WebBaseURL = "https://www.nasjonalmuseet.no/en/"

	// LicenseURL is the licence of the museum's photographs (CC BY 4.0), as its object pages link it.
	LicenseURL = "https://creativecommons.org/licenses/by/4.0/"

	// ImageHost is the museum's IIIF image server; image_url values in the collection file are
	// "<ImageHost><file>/full/!3840,3840/0/default.jpg" (the server gives at most 4000 px).
	ImageHost = "https://ms01.nasjonalmuseet.no/iip/?iiif=/tif/"

	// ObjectURL is the start of a work's page on the museum's website.
	ObjectURL = "https://www.nasjonalmuseet.no/en/collection/object/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "nm_highlights"

	// pageSize is how many works one FetchImages call returns.
	pageSize = 10

	// previewLicence is the preview pages' last line (F2, G-F1), in English: the page is made once
	// and the line is also its translation key.
	previewLicence = "Images: Nasjonalmuseet, CC BY 4.0. Thumbnails resized."
)
