package pinakothek

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "Pinakothek"

	// WebBaseURL is the collections website.
	WebBaseURL = "https://www.sammlung.pinakothek.de/en/"

	// LicenseURL is the licence of the museum's photographs of public-domain works.
	LicenseURL = "https://creativecommons.org/licenses/by-sa/4.0/"

	// ImageHost is the image CDN. Its addresses are signed: only the full-size copy listed on
	// each work's page can be used, so image_url values are those addresses as they are.
	ImageHost = "https://cdn.thenetexperts.info/image/authenticated/"

	// ObjectURL is the start of a work's page on the collections website.
	ObjectURL = "https://www.sammlung.pinakothek.de/en/artwork/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "pk_highlights"

	// pageSize is how many works one FetchImages call returns.
	pageSize = 10

	// previewLicence ends the preview pages (F2, G-F1). The thumbnails in them are adaptations of
	// CC BY-SA photographs, so they are under CC BY-SA 4.0 too, whatever the program's licence.
	previewLicence = "Images: Bayerische Staatsgemäldesammlungen, CC BY-SA 4.0. The resized thumbnails on this page are also CC BY-SA 4.0."
)
