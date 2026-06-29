// Package thumbnail enables online resolution of the thumbnail.
// If the device can't reach it, then the device falls back to on-device creation
package thumbnail

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Resolver struct {
	db         *sql.DB
	httpClient *http.Client
	lastfmKey  string
}

func NewResolver(db *sql.DB) *Resolver {
	return &Resolver{
		db:         db,
		httpClient: &http.Client{Timeout: 8 * time.Second},
		lastfmKey:  os.Getenv("LASTFM_API_KEY"),
	}
}

// Resolve -> The meat of it: Returns cover art url from artist+album.
// Priority: DB cache -> MusicBrainz Cover Art Archive -> Last.fm -> ""
func (r *Resolver) Resolve(artist, album string) (string, error) {
	fmt.Printf("[Thumbnail Resolver] Resolving thumbnail for artist: '%s', album: '%s'\n", artist, album)
	cacheKey := artist + "::" + album

	// check DB
	var cached string
	err := r.db.QueryRow(
		`SELECT remote_url FROM thumbnail_cache where cache_key = $1 AND remote_url IS NOT NULL`,
		cacheKey,
	).Scan(&cached)
	if err == nil && cached != "" {
		fmt.Printf("[Thumbnail Resolver] Cache hit: '%s' -> %s\n", cacheKey, cached)
		return cached, nil
	}

	fmt.Printf("[Thumbnail Resolver] Cache miss for: '%s'\n", cacheKey)

	// Go to MusicBrainz -> Cover Art Archive
	fmt.Printf("[Thumbnail Resolver] Fetching from MusicBrainz Cover Art Archive...\n")
	mbURL, err := r.musicBrainz(artist, album)
	if err == nil && mbURL != "" {
		fmt.Printf("[Thumbnail Resolver] MusicBrainz resolved: %s\n", mbURL)
		r.cache(cacheKey, mbURL)
		return mbURL, nil
	}
	if err != nil {
		fmt.Printf("[Thumbnail Resolver] MusicBrainz failed: %v\n", err)
	}

	// Last.fm
	if r.lastfmKey != "" {
		fmt.Printf("[Thumbnail Resolver] Fetching from Last.fm...\n")
		lfURL, err := r.lastfm(artist, album)
		if err == nil && lfURL != "" {
			fmt.Printf("[Thumbnail Resolver] Last.fm resolved: %s\n", lfURL)
			r.cache(cacheKey, lfURL)
			return lfURL, nil
		}
		if err != nil {
			fmt.Printf("[Thumbnail Resolver] Last.fm failed: %v\n", err)
		}
	} else {
		fmt.Printf("[Thumbnail Resolver] Last.fm API Key is not configured\n")
	}

	// Generate on the flutter side
	fmt.Printf("[Thumbnail Resolver] Could not resolve online. Falling back to local generation.\n")
	return "", nil
}

func (r *Resolver) musicBrainz(artist, album string) (string, error) {
	query := url.QueryEscape(fmt.Sprintf(`release:"%s" AND artist:"%s"`, album, artist))
	searchURL := fmt.Sprintf(
		"https://musicbrainz.org/ws/2/release/query?=%s&limit=1&fmt=json",
		query,
	)
	req, _ := http.NewRequest(http.MethodGet, searchURL, nil)
	req.Header.Set("User-Agent", "Tunely/1.0 (tiruskhamasi@gmail.com)")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Release []struct {
			ID string `json:"id"`
		} `json:"releases"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Release) == 0 {
		return "", fmt.Errorf("no releases found")
	}

	mbid := result.Release[0].ID
	artURL := fmt.Sprintf("https://coverartarchive.org/release/%s/front-250", mbid)
	headResp, err := r.httpClient.Head(artURL)
	if err != nil || headResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no cover art")
	}
	return artURL, nil
}

func (r *Resolver) lastfm(artist, album string) (string, error) {
	apiURL := fmt.Sprintf(
		"https://ws.audioscrobbler.com/2.0/?method=album.getinfo&api_key=%s&artist=%s&album=%s&format=json",
		r.lastfmKey,
		url.QueryEscape(artist),
		url.QueryEscape(album),
	)

	resp, err := r.httpClient.Get(apiURL)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Album struct {
			Image []struct {
				Text string `json:"#text"`
				Size string `json:"size"`
			} `json:"image"`
		} `json:"album"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	// Prefer "extra-large" image for cover art
	for _, img := range result.Album.Image {
		if img.Size == "extralarge" && img.Text != "" && !strings.HasPrefix(img.Text, "2a96cbd8b46e442fc41c2b86b821562f.png") {
			return img.Text, nil
		}
	}
	return "", fmt.Errorf("no usable image from last.fm")
}

func (r *Resolver) cache(key, url string) {
	r.db.Exec(
		`INSERT INTO thumbnail_cache (cache_key, remote_url)
		 VALUES ($1, $2)
		 ON CONFLICT (cache_key) DO UPDATE SET remote_url = $2, cached_at=NOW()
		`,
		key, url,
	)
}
