package wallpaper

import (
	"log"
)

// MigrationFunc defines a single migration step.
// It returns true if the configuration was modified.
type MigrationFunc func(*Config) (bool, error)

// MigrationChain manages a sequence of migration steps.
type MigrationChain struct {
	Steps []MigrationFunc
}

// NewMigrationChain creates a new chain with the standard migration order.
func NewMigrationChain() *MigrationChain {
	return &MigrationChain{
		Steps: []MigrationFunc{
			EnsureFavoritesStep,
			LoadAvoidSetStep,
			BackfillWallhavenStep,
			BackfillPexelsStep,
			UnifyQueriesStep,
			BackfillUnifiedStep,
			SanitizeFaceSettingsStep,
			PruneStaleFavoritesStep,
			EnsureManagedFavoritesStep,
			RenameMetBestOfStep,
			AddFirstNewMuseumsStep,
			AddFinnishNationalGalleryStep,
			AddSmithsonianAsianArtStep,
			AddColBaseStep,
			AddNasjonalmuseetStep,
			AddLACMAStep,
			AddPinakothekStep,
			UpdateCollisionsStep,
			FixSmartFitFlexibilityStep,
			FixFacePriorityStep,
			FixCommonsFavoriteLinksStep,
		},
	}
}

// Execute benchmarks the chain and saves if any changes occurred.
func (mc *MigrationChain) Execute(cfg *Config) error {
	anyChanged := false
	for _, step := range mc.Steps {
		changed, err := step(cfg)
		if err != nil {
			return err
		}
		if changed {
			anyChanged = true
		}
	}

	if anyChanged {
		cfg.save()
	}
	return nil
}

// FixSmartFitFlexibilityStep fixes the crop strategy at Flexibility (S2-9, v31). The setting is
// gone from the Wallpaper page: Smart crop always crops to fill the screen, so a saved Quality or
// Disabled choice is ignored from now on.
func FixSmartFitFlexibilityStep(cfg *Config) (bool, error) {
	current := cfg.IntWithFallback(SmartFitModePrefKey, -1)
	if current == int(SmartFitAggressive) {
		return false, nil
	}
	// No saved mode: the older keys decide, and by default they already mean Flexibility.
	if current == -1 && cfg.BoolWithFallback(SmartFitPrefKey, true) && cfg.BoolWithFallback("UnlockAspectRatio", true) {
		return false, nil
	}
	log.Println("Migration: Fixing the crop strategy at Flexibility.")
	cfg.SetInt(SmartFitModePrefKey, int(SmartFitAggressive))
	return true, nil
}

// FixFacePriorityStep fixes the face setting at Balanced: Face Crop on, Face Boost off (S2-10,
// v33). The Face priority row is gone, so a saved Off, Boost or other choice is ignored.
func FixFacePriorityStep(cfg *Config) (bool, error) {
	if cfg.BoolWithFallback(FaceCropPrefKey, true) && !cfg.BoolWithFallback(FaceBoostPrefKey, false) {
		return false, nil
	}
	log.Println("Migration: Fixing Face priority at Balanced.")
	cfg.SetBool(FaceCropPrefKey, true)
	cfg.SetBool(FaceBoostPrefKey, false)
	return true, nil
}

// EnsureFavoritesStep ensures the Favorites query exists using the correct ID.
func EnsureFavoritesStep(cfg *Config) (bool, error) {
	hasFavorites := false
	for _, q := range cfg.Queries {
		if q.ID == FavoritesQueryID {
			hasFavorites = true
			break
		}
	}
	if !hasFavorites {
		log.Println("Migration: Adding missing Favorites query to configuration.")
		favQuery := ImageQuery{
			ID:          FavoritesQueryID,
			Description: "Favorite Images",
			URL:         FavoritesQueryID,
			Active:      true,
			Provider:    "Favorites",
			Managed:     true, // Ensure new Favorites are managed
		}
		cfg.Queries = append(cfg.Queries, favQuery)
		return true, nil
	}
	return false, nil
}

// LoadAvoidSetStep populates the sync.Map from the loaded AvoidSet map.
// It also cleans up legacy un-namespaced IDs (e.g. "24645") that cause
// cross-provider collisions. Only properly namespaced IDs (containing "_")
// are kept.
func LoadAvoidSetStep(cfg *Config) (bool, error) {
	if cfg.AvoidSet == nil {
		return false, nil
	}
	changed := false
	for k := range cfg.AvoidSet {
		// Only purge strictly numeric legacy IDs (e.g. "24645").
		// These caused collisions between different providers in older versions.
		// Modern namespaced IDs and local file paths are spared.
		isLegacyNumeric := true
		for _, char := range k {
			if char < '0' || char > '9' {
				isLegacyNumeric = false
				break
			}
		}

		if isLegacyNumeric {
			log.Printf("Migration: Removing legacy un-namespaced numeric blocklist entry: %s", k)
			delete(cfg.AvoidSet, k)
			changed = true
			continue
		}
		// Hydrate avoidMap as we go (Redundant but safe for direct step callers)
		cfg.avoidMap.Store(k, true)
	}
	return changed, nil
}

// BackfillWallhavenStep generates IDs for legacy Wallhaven queries.
func BackfillWallhavenStep(cfg *Config) (bool, error) {
	changed := false
	for i, q := range cfg.ImageQueries {
		if q.ID == "" {
			cfg.ImageQueries[i].ID = GenerateQueryID(q.URL)
			changed = true
		}
	}
	return changed, nil
}

// BackfillPexelsStep generates IDs for legacy Pexels queries.
func BackfillPexelsStep(cfg *Config) (bool, error) {
	changed := false
	for i, q := range cfg.PexelsQueries {
		if q.ID == "" {
			cfg.PexelsQueries[i].ID = GenerateQueryID(q.URL)
			changed = true
		}
	}
	return changed, nil
}

// UnifyQueriesStep merges legacy query lists into the main Queries list.
func UnifyQueriesStep(cfg *Config) (bool, error) {
	if len(cfg.ImageQueries) > 0 || len(cfg.PexelsQueries) > 0 {
		log.Print("Migrating legacy queries to unified list...")
		for _, q := range cfg.ImageQueries {
			q.Provider = "Wallhaven"
			cfg.Queries = append(cfg.Queries, q)
		}
		for _, q := range cfg.PexelsQueries {
			q.Provider = "Pexels"
			cfg.Queries = append(cfg.Queries, q)
		}

		// Clear legacy lists
		cfg.ImageQueries = make([]ImageQuery, 0)
		cfg.PexelsQueries = make([]ImageQuery, 0)
		return true, nil
	}
	return false, nil
}

// BackfillUnifiedStep ensures IDs and Providers are set for all queries in the unified list.
func BackfillUnifiedStep(cfg *Config) (bool, error) {
	changed := false
	for i, q := range cfg.Queries {
		if q.ID == "" {
			cfg.Queries[i].ID = GenerateQueryID(q.URL)
			changed = true
		}
		if q.Provider == "" {
			cfg.Queries[i].Provider = "Wallhaven"
			changed = true
		}
	}
	return changed, nil
}

// SanitizeFaceSettingsStep ensures Face Boost and Face Crop are not both enabled.
func SanitizeFaceSettingsStep(cfg *Config) (bool, error) {
	faceCrop := cfg.BoolWithFallback(FaceCropPrefKey, false)
	faceBoost := cfg.BoolWithFallback(FaceBoostPrefKey, false)

	if faceCrop && faceBoost {
		cfg.SetBool(FaceBoostPrefKey, false)
		// This modifies preference store directly, but doesn't necessarily dirty the struct fields unless we re-read.
		// However, loadFromPrefs doesn't set struct fields for these prefs, getters read directly.
		// So this is a side-effect. We return false because `cfg.save()` might not save preferences, only struct JSON?
		// Wait, `cfg.save()` marshals `Config` to JSON string and stores in `WallhavenConfigPrefKey`.
		// Face settings are separate keys.
		// So `cfg.save()` won't help persist Face settings changes if they are separate prefs.
		// But `SetBool` saves immediately to Fyne prefs.
		return false, nil
	}
	return false, nil
}

// PruneStaleFavoritesStep removes legacy "Favorites" queries with incorrect IDs.
func PruneStaleFavoritesStep(cfg *Config) (bool, error) {
	var finalQueries []ImageQuery
	changed := false

	for _, q := range cfg.Queries {
		if q.Provider == "Favorites" && q.ID != FavoritesQueryID {
			log.Printf("Migration: Pruning stale Favorites query: %s", q.ID)
			changed = true
			continue
		}
		finalQueries = append(finalQueries, q)
	}

	if changed {
		cfg.Queries = finalQueries
	}
	return changed, nil
}

// UpdateCollisionsStep ensures no ID collisions by regenerating IDs with provider prefix.
func UpdateCollisionsStep(cfg *Config) (bool, error) {
	changed := false
	for i := range cfg.Queries {
		if cfg.Queries[i].Provider == "Favorites" {
			continue
		}
		// Generate new ID using provider + URL
		newID := GenerateQueryID(cfg.Queries[i].Provider + ":" + cfg.Queries[i].URL)
		if cfg.Queries[i].ID != newID {
			log.Printf("Migration: Updating query ID for %s: %s -> %s", cfg.Queries[i].Provider, cfg.Queries[i].ID, newID)
			cfg.Queries[i].ID = newID
			changed = true
		}
	}
	return changed, nil
}

// RenameMetBestOfStep renames the Met default collection key. Early builds shipped it as
// "spice_melange"; docs/collections/metmuseum.json now calls it "metmuseum_best_of", so a query that
// still names the old key finds no collection and the Met returns no images. If the user already has
// a "metmuseum_best_of" query, the old one is dropped instead of duplicated.
func RenameMetBestOfStep(cfg *Config) (bool, error) {
	const oldKey, newKey = "spice_melange", "metmuseum_best_of"
	hasNew := false
	for _, q := range cfg.Queries {
		if q.Provider == "MetMuseum" && q.URL == newKey {
			hasNew = true
			break
		}
	}

	changed := false
	kept := make([]ImageQuery, 0, len(cfg.Queries))
	for _, q := range cfg.Queries {
		if q.Provider == "MetMuseum" && q.URL == oldKey {
			changed = true
			if hasNew {
				log.Printf("Migration: Dropping Met query %q, %q already exists", oldKey, newKey)
				continue
			}
			log.Printf("Migration: Renaming Met collection %q to %q", oldKey, newKey)
			q.URL = newKey
			hasNew = true
		}
		kept = append(kept, q)
	}
	if changed {
		cfg.Queries = kept
	}
	return changed, nil
}

// EnsureManagedFavoritesStep ensures existing Favorites queries are marked as Managed.
func EnsureManagedFavoritesStep(cfg *Config) (bool, error) {
	changed := false
	for i := range cfg.Queries {
		if cfg.Queries[i].Provider == "Favorites" && !cfg.Queries[i].Managed {
			log.Printf("Migration: Marking Favorites query as managed: %s", cfg.Queries[i].ID)
			cfg.Queries[i].Managed = true
			changed = true
		}
	}
	return changed, nil
}

// firstNewMuseumsMigration is the AppliedMigrations name of AddFirstNewMuseumsStep.
const firstNewMuseumsMigration = "add_nga_yale_paris_musees"

// firstNewMuseumQueries are the highlights collections of the museums added after v1.0 of the
// museum list: the National Gallery of Art, Yale and Paris Musées. They are also in
// asset/text/default_config.json, which is what new users start from.
var firstNewMuseumQueries = []ImageQuery{
	{Description: "⭐ Best of NGA", URL: "nga_masterpieces", Provider: "NationalGalleryOfArt"},
	{Description: "⭐ Best of Yale", URL: "yale_masterpieces", Provider: "YaleUniversityArtCollections"},
	{Description: "⭐ Best of Paris Musées", URL: "pm_masterpieces", Provider: "ParisMusees"},
}

func (c *Config) migrationApplied(name string) bool {
	for _, n := range c.AppliedMigrations {
		if n == name {
			return true
		}
	}
	return false
}

// AddFirstNewMuseumsStep turns on the highlights of the three museums added after the first
// release for people who already have settings, as new users get them from the default config.
func AddFirstNewMuseumsStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, firstNewMuseumsMigration, firstNewMuseumQueries), nil
}

// finnishNationalGalleryMigration is the AppliedMigrations name of AddFinnishNationalGalleryStep.
const finnishNationalGalleryMigration = "add_finnish_national_gallery"

// finnishNationalGalleryQueries is the highlights collection of the Finnish National Gallery,
// added in v1.4. It is also in asset/text/default_config.json.
var finnishNationalGalleryQueries = []ImageQuery{
	{Description: "⭐ Finnish Golden Age", URL: "fng_golden_age", Provider: "FinnishNationalGallery"},
}

// AddFinnishNationalGalleryStep turns on the Finnish National Gallery's highlights for people who
// already have settings, by the same rules as AddFirstNewMuseumsStep.
func AddFinnishNationalGalleryStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, finnishNationalGalleryMigration, finnishNationalGalleryQueries), nil
}

// smithsonianAsianArtMigration is the AppliedMigrations name of AddSmithsonianAsianArtStep.
const smithsonianAsianArtMigration = "add_smithsonian_asian_art"

// smithsonianAsianArtQueries is the highlights collection of the Smithsonian National Museum of
// Asian Art, added in v1.4. It is also in asset/text/default_config.json.
var smithsonianAsianArtQueries = []ImageQuery{
	{Description: "⭐ Best of the Freer", URL: "nmaa_highlights", Provider: "SmithsonianAsianArt"},
}

// AddSmithsonianAsianArtStep turns on the Smithsonian National Museum of Asian Art's highlights
// for people who already have settings, by the same rules as AddFirstNewMuseumsStep.
func AddSmithsonianAsianArtStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, smithsonianAsianArtMigration, smithsonianAsianArtQueries), nil
}

// colBaseMigration is the AppliedMigrations name of AddColBaseStep.
const colBaseMigration = "add_colbase"

// colBaseQueries is the highlights collection of Japan's national museums (ColBase), added in
// v1.4. It is also in asset/text/default_config.json.
var colBaseQueries = []ImageQuery{
	{Description: "⭐ National Treasures", URL: "colbase_highlights", Provider: "ColBase"},
}

// AddColBaseStep turns on the national museums' highlights for people who already have settings,
// by the same rules as AddFirstNewMuseumsStep.
func AddColBaseStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, colBaseMigration, colBaseQueries), nil
}

// nasjonalmuseetMigration is the AppliedMigrations name of AddNasjonalmuseetStep.
const nasjonalmuseetMigration = "add_nasjonalmuseet"

// nasjonalmuseetQueries is the highlights collection of the National Museum of Norway, added in
// v1.4. It is also in asset/text/default_config.json.
var nasjonalmuseetQueries = []ImageQuery{
	{Description: "⭐ Masterpieces of the National Museum", URL: "nm_highlights", Provider: "Nasjonalmuseet"},
}

// AddNasjonalmuseetStep turns on the National Museum of Norway's highlights for people who already
// have settings, by the same rules as AddFirstNewMuseumsStep.
func AddNasjonalmuseetStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, nasjonalmuseetMigration, nasjonalmuseetQueries), nil
}

// lacmaMigration is the AppliedMigrations name of AddLACMAStep.
const lacmaMigration = "add_lacma"

// lacmaQueries is the highlights collection of the Los Angeles County Museum of Art, added in
// v1.4. It is also in asset/text/default_config.json.
var lacmaQueries = []ImageQuery{
	{Description: "⭐ Masterpieces of LACMA", URL: "lacma_highlights", Provider: "LACMA"},
}

// AddLACMAStep turns on LACMA's highlights for people who already have settings, by the same
// rules as AddFirstNewMuseumsStep.
func AddLACMAStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, lacmaMigration, lacmaQueries), nil
}

// pinakothekMigration is the AppliedMigrations name of AddPinakothekStep.
const pinakothekMigration = "add_pinakothek"

// pinakothekQueries is the highlights collection of the Bavarian State Painting Collections
// (Munich), added in v1.4. It is also in asset/text/default_config.json.
var pinakothekQueries = []ImageQuery{
	{Description: "⭐ Masterpieces of the Pinakotheken", URL: "pk_highlights", Provider: "Pinakothek"},
}

// AddPinakothekStep turns on the Munich highlights for people who already have settings, by the
// same rules as AddFirstNewMuseumsStep.
func AddPinakothekStep(cfg *Config) (bool, error) {
	return addMuseumsOnce(cfg, pinakothekMigration, pinakothekQueries), nil
}

// addMuseumsOnce adds and turns on the given museum collections. It runs once per name: it
// records the name in AppliedMigrations, so a user who later turns a museum off or removes it does
// not get it back. A museum the user already has any query for, on or off, is left as it is. It
// reports whether it changed the config (recording the name counts).
func addMuseumsOnce(cfg *Config, name string, queries []ImageQuery) bool {
	if cfg.migrationApplied(name) {
		return false
	}
	for _, want := range queries {
		exists := false
		for _, q := range cfg.Queries {
			if q.Provider == want.Provider {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		log.Printf("Migration: Turning on %s (%s)", want.Description, want.Provider)
		want.ID = GenerateQueryID(want.Provider + ":" + want.URL)
		want.Active = true
		cfg.Queries = append(cfg.Queries, want)
	}
	cfg.AppliedMigrations = append(cfg.AppliedMigrations, name)
	return true
}
