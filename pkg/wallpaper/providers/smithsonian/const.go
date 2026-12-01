package smithsonian

import "time"

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "SmithsonianAsianArt"

	// WebBaseURL is the museum's website.
	WebBaseURL = "https://asia.si.edu/"

	// LicenseURL is the Smithsonian's Open Access (CC0) programme.
	LicenseURL = "https://www.si.edu/openaccess"

	// ImageHost is where the image files live: the Smithsonian Open Access data set on Amazon S3,
	// "<ImageHost><idsId>.jpg". The Smithsonian's own image server (ids.si.edu) can scale images,
	// but its robots.txt turns away every program, so the app takes the published files instead.
	ImageHost = "https://smithsonian-open-access.s3-us-west-2.amazonaws.com/media/fs/"

	// ObjectURL is the start of a work's page on the museum's website.
	ObjectURL = "https://asia.si.edu/object/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "nmaa_highlights"

	// pageSize is how many works one FetchImages call returns. The files are up to 20 MB, so the
	// pages are kept small.
	pageSize = 10

	// maxFileBytes is the largest image file the collection file may name. The files are not
	// scaled by the server, so a larger one costs too much to download for a wallpaper.
	maxFileBytes = 20_000_000

	// imageHeaderTimeout and imageRequestTimeout bound an image download: the files are up to
	// 20 MB, more than the app's usual one-minute limit allows on a slow line.
	imageHeaderTimeout  = 30 * time.Second
	imageRequestTimeout = 3 * time.Minute
)
