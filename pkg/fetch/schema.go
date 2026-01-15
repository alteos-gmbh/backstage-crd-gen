package fetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

const userAgent = "backstage-crd-gen"

const (
	githubAPILatestRelease = "https://api.github.com/repos/backstage/backstage/releases/latest"
	rawGitHubBaseURL       = "https://raw.githubusercontent.com/backstage/backstage"
	schemaBasePath         = "packages/catalog-model/src/schema"
)

// Schema file names to fetch
var schemaFiles = []string{
	"Entity.schema.json",
	"EntityMeta.schema.json",
	"EntityEnvelope.schema.json",
	"kinds/Component.v1alpha1.schema.json",
	"kinds/API.v1alpha1.schema.json",
	"kinds/System.v1alpha1.schema.json",
	"kinds/Domain.v1alpha1.schema.json",
	"kinds/Resource.v1alpha1.schema.json",
	"kinds/Group.v1alpha1.schema.json",
	"kinds/User.v1alpha1.schema.json",
	"kinds/Location.v1alpha1.schema.json",
}

// SchemaMap maps schema file names to their raw JSON content
type SchemaMap map[string][]byte

// ResolveLatestVersion fetches the latest Backstage release version from GitHub
func ResolveLatestVersion() (string, error) {
	req, err := http.NewRequest(http.MethodGet, githubAPILatestRelease, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch latest release: %w", err)
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("failed to decode release response: %w", err)
	}

	if release.TagName == "" {
		return "", fmt.Errorf("no tag name found in release response")
	}

	return release.TagName, nil
}

// FetchSchemas downloads all Backstage catalog schemas for the given version
func FetchSchemas(version string) (SchemaMap, error) {
	schemas := make(SchemaMap)

	for _, file := range schemaFiles {
		url := fmt.Sprintf("%s/%s/%s/%s", rawGitHubBaseURL, version, schemaBasePath, file)

		content, err := fetchURL(url)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch %s: %w", file, err)
		}

		schemas[file] = content
	}

	return schemas, nil
}

func fetchURL(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}

	return io.ReadAll(resp.Body)
}
