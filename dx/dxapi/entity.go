package dxapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// API model structs for unmarshalling API responses

type APIEntity struct {
	Id          string                 `json:"id,omitempty"`
	Identifier  string                 `json:"identifier"`
	Name        *string                `json:"name,omitempty"`
	Type        string                 `json:"type"`
	Description *string                `json:"description,omitempty"`
	CreatedAt   string                 `json:"created_at,omitempty"`
	UpdatedAt   string                 `json:"updated_at,omitempty"`
	OwnerTeams  []APIOwnerTeam         `json:"owner_teams,omitempty"`
	OwnerUsers  []APIOwnerUser         `json:"owner_users,omitempty"`
	Domain      *APIDomain             `json:"domain,omitempty"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Aliases     map[string][]APIAlias  `json:"aliases,omitempty"`
}

type APIOwnerTeam struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type APIOwnerUser struct {
	Id    string `json:"id"`
	Email string `json:"email"`
}

type APIDomain struct {
	Identifier string `json:"identifier"`
}

type EntityNotFoundError struct {
	Identifier string
}

func (e *EntityNotFoundError) Error() string {
	return fmt.Sprintf("entity not found: %s", e.Identifier)
}

type APIAlias struct {
	Identifier         string  `json:"identifier"`
	InstanceIdentifier *string `json:"instance_identifier,omitempty"`
}

// APIEntityResponse is the top-level response from the DX API for entity endpoints.
//
// Example:
//
// ```json
// { "ok": true, "entity": { ... } }
// ```.
type APIEntityResponse struct {
	Ok     bool      `json:"ok"`
	Entity APIEntity `json:"entity"`
}

// APIEntitiesListResponse is the top-level response from the DX API for the entities.list endpoint.
type APIEntitiesListResponse struct {
	Ok               bool        `json:"ok"`
	Entities         []APIEntity `json:"entities"`
	ResponseMetadata struct {
		NextCursor string `json:"next_cursor"`
	} `json:"response_metadata"`
}

// ListEntitiesOptions contains optional parameters for ListEntities.
type ListEntitiesOptions struct {
	SearchTerm *string // Filter entities by search term.
}

func (c *Client) ListEntities(ctx context.Context, entityType string, opts *ListEntitiesOptions) ([]APIEntity, error) {
	tflog.Info(ctx, fmt.Sprintf("Calling ListEntities for type: %s", entityType))

	var allEntities []APIEntity
	cursor := ""

	for {
		urlStr := fmt.Sprintf("%s/catalog.entities.list?type=%s&limit=50", c.baseURL, url.QueryEscape(entityType))
		if cursor != "" {
			urlStr += "&cursor=" + url.QueryEscape(cursor)
		}
		if opts != nil && opts.SearchTerm != nil && *opts.SearchTerm != "" {
			urlStr += "&search_term=" + url.QueryEscape(*opts.SearchTerm)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		setRequestHeaders(req, c)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("making HTTP request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("unexpected status code: %d, response body: %s, error: %w", resp.StatusCode, string(body), err)
		}

		var apiResp APIEntitiesListResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, fmt.Errorf("decoding API response: %w", err)
		}

		allEntities = append(allEntities, apiResp.Entities...)

		if apiResp.ResponseMetadata.NextCursor == "" {
			break
		}
		cursor = apiResp.ResponseMetadata.NextCursor
	}

	tflog.Info(ctx, fmt.Sprintf("ListEntities returned %d entities", len(allEntities)))
	return allEntities, nil
}

func (c *Client) CreateEntity(ctx context.Context, payload map[string]interface{}) (*APIEntityResponse, error) {
	tflog.Info(ctx, "Calling CreateEntity")

	body, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling payload: %w", err)
	}

	url := fmt.Sprintf("%s/catalog.entities.create", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	setRequestHeaders(req, c)

	tflog.Info(ctx, fmt.Sprintf("Request body:\n%s", string(body)))

	// Make the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, response body: %s, error: %w", resp.StatusCode, string(body), err)
	}

	// Decode the response into the APIEntityResponse struct
	var apiResp APIEntityResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decoding API response: %w", err)
	}

	// Log the API response for debugging
	if respJson, err := json.MarshalIndent(apiResp, "", "  "); err == nil {
		tflog.Info(ctx, fmt.Sprintf("API Response from CreateEntity:\n%s", string(respJson)))
	} else {
		tflog.Debug(ctx, "Could not marshal API response", map[string]interface{}{
			"error": err,
		})
	}

	// Return the APIEntityResponse object
	return &apiResp, nil
}

func (c *Client) GetEntity(ctx context.Context, identifier string) (*APIEntityResponse, error) {
	urlStr := fmt.Sprintf("%s/catalog.entities.info?identifier=%s", c.baseURL, url.QueryEscape(identifier))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	setRequestHeaders(req, c)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, &EntityNotFoundError{Identifier: identifier}
	}

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, response body: %s, error: %w", resp.StatusCode, string(body), err)
	}

	var apiResp APIEntityResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decoding API response: %w", err)
	}

	// Log the API response for debugging
	if respJson, err := json.MarshalIndent(apiResp, "", "  "); err == nil {
		tflog.Info(ctx, fmt.Sprintf("API Response from GetEntity:\n%s", string(respJson)))
	} else {
		tflog.Debug(ctx, "Could not marshal API response", map[string]interface{}{
			"error": err,
		})
	}

	return &apiResp, nil
}

func (c *Client) UpdateEntity(ctx context.Context, payload map[string]interface{}) (*APIEntityResponse, error) {
	tflog.Info(ctx, "Calling UpdateEntity")

	body, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling payload: %w", err)
	}

	url := fmt.Sprintf("%s/catalog.entities.update", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	setRequestHeaders(req, c)

	tflog.Info(ctx, fmt.Sprintf("Request body:\n%s", string(body)))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, err := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, response body: %s, error: %w", resp.StatusCode, string(body), err)
	}

	var apiResp APIEntityResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decoding API response: %w", err)
	}

	// Log the API response for debugging
	if respJson, err := json.MarshalIndent(apiResp, "", "  "); err == nil {
		tflog.Info(ctx, fmt.Sprintf("API Response from UpdateEntity:\n%s", string(respJson)))
	} else {
		tflog.Debug(ctx, "Could not marshal API response", map[string]interface{}{
			"error": err,
		})
	}

	return &apiResp, nil
}

func (c *Client) DeleteEntity(ctx context.Context, identifier string) (bool, error) {
	tflog.Info(ctx, "Calling DeleteEntity")
	tflog.Info(ctx, fmt.Sprintf("Deleting entity with identifier: %s", identifier))

	urlStr := fmt.Sprintf("%s/catalog.entities.delete?identifier=%s", c.baseURL, url.QueryEscape(identifier))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlStr, nil)
	if err != nil {
		return false, fmt.Errorf("creating request: %w", err)
	}

	setRequestHeaders(req, c)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, err := io.ReadAll(resp.Body)
		return false, fmt.Errorf("unexpected status code: %d, response body: %s, error: %w", resp.StatusCode, string(body), err)
	}

	return true, nil
}
