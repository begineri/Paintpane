package colbase

import "time"

const (
	// ProviderName is the stable identifier used for configuration and registration.
	ProviderName = "ColBase"

	// WebBaseURL is ColBase, the collection database of Japan's National Institutes for Cultural
	// Heritage (Tokyo, Kyoto, Nara and Kyushu National Museums).
	WebBaseURL = "https://colbase.nich.go.jp/"

	// LicenseURL is ColBase's terms of use: free use, commercial use included, on condition that
	// the source is credited and an edited image is said to be edited.
	LicenseURL = "https://colbase.nich.go.jp/pages/term"

	// ImageHost is where the image files live: "<ImageHost><museum>/<number>/image/<file>". The
	// address answers with a redirect to a signed address on the same host, which the client
	// follows; the collection file keeps the stable address.
	ImageHost = "https://colbase.nich.go.jp/media/"

	// ObjectURL is the start of a work's page on ColBase.
	ObjectURL = "https://colbase.nich.go.jp/collection_items/"

	// CollectionHighlights is the collection used when a saved collection key is unknown.
	CollectionHighlights = "colbase_highlights"

	// pageSize is how many works one FetchImages call returns.
	pageSize = 10

	// The server is slow to start an answer (about 2 seconds, measured 2026-11-30: a whole
	// 0.3-2 MB file in 3-6 seconds, median 3.5), and was much slower while busy.
	imageHeaderTimeout  = 45 * time.Second
	imageRequestTimeout = 3 * time.Minute
)
