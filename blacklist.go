package aurora

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ErrBlacklistEntryExists is returned by BlacklistService.Add when the
// organization already lists the same value under the same type. Match it
// with errors.Is; the error also wraps the *APIError.
var ErrBlacklistEntryExists = errors.New("aurora: blacklist entry already exists")

// BlacklistService manages the organization's blacklist: the values Aurora's
// blacklist rule nodes look a transaction's fields up in. The API key's role
// needs the blacklist permissions.
type BlacklistService struct {
	client *Client
}

// BlacklistAddRequest is the input to BlacklistService.Add.
type BlacklistAddRequest struct {
	// Type is the transaction field the value is compared with, by its JSON
	// key, such as FieldPhone or "tax_registry_number". A rule node looks up
	// only the entries of its own field. Required.
	Type string `json:"type"`
	// Value is compared case-insensitively as written, unless the rule node
	// compares phone numbers in their standard form. Required.
	Value string `json:"value"`
	// Reason says why the value is listed, such as "merchant closed for
	// fraud". Required.
	Reason string `json:"reason"`
}

// BlacklistListRequest filters BlacklistService.List. Empty fields do not
// filter.
type BlacklistListRequest struct {
	// Type returns only the entries of this field.
	Type string
	// Value returns the entries whose value contains it.
	Value string
	// Page is the page to return, from 1. Zero means 1.
	Page int
	// PerPage is the number of entries on a page. Zero means Aurora's
	// default, 10.
	PerPage int
}

// BlacklistEntry is a value on the blacklist.
type BlacklistEntry struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Value     string `json:"value"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"created_at"`
}

// BlacklistListResponse is one page of entries, newest first.
type BlacklistListResponse struct {
	Page       int              `json:"page"`
	PerPage    int              `json:"per_page"`
	Total      int              `json:"total"`
	TotalPages int              `json:"total_pages"`
	Entries    []BlacklistEntry `json:"rows"`
}

// Add puts a value on the organization's blacklist. Aurora does not return
// the new entry; use List to find its ID. A value already listed under the
// same type returns ErrBlacklistEntryExists. A request that fails validation
// returns a *ValidationError without contacting Aurora.
func (s *BlacklistService) Add(ctx context.Context, req *BlacklistAddRequest) error {
	if err := req.validate(); err != nil {
		return err
	}

	httpReq, err := s.client.newRequest(ctx, http.MethodPost, pathBlacklist, req)
	if err != nil {
		return err
	}

	err = s.client.do(httpReq, nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnprocessableEntity {
		return errors.Join(ErrBlacklistEntryExists, err)
	}
	return err
}

// List returns one page of the organization's blacklist. A nil req lists the
// first page of every entry.
func (s *BlacklistService) List(ctx context.Context, req *BlacklistListRequest) (*BlacklistListResponse, error) {
	if req == nil {
		req = &BlacklistListRequest{}
	}
	if req.Page < 0 || req.PerPage < 0 {
		return nil, &ValidationError{Field: "page", Message: "page and per_page must not be negative"}
	}

	query := url.Values{}
	if req.Type != "" {
		query.Set("type", req.Type)
	}
	if req.Value != "" {
		query.Set("value", req.Value)
	}
	if req.Page > 0 {
		query.Set("page", strconv.Itoa(req.Page))
	}
	if req.PerPage > 0 {
		query.Set("per_page", strconv.Itoa(req.PerPage))
	}
	path := pathBlacklist
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	httpReq, err := s.client.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp BlacklistListResponse
	if err := s.client.do(httpReq, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Delete takes the entry with the given ID off the blacklist.
func (s *BlacklistService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return &ValidationError{Field: "id", Message: "id is required"}
	}

	httpReq, err := s.client.newRequest(ctx, http.MethodDelete, pathBlacklist+"/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	return s.client.do(httpReq, nil)
}

// validate applies Aurora's own checks before sending, so a request Aurora
// would reject fails without a network call.
func (req *BlacklistAddRequest) validate() error {
	switch {
	case req == nil:
		return &ValidationError{Field: "request", Message: "request is required"}
	case strings.TrimSpace(req.Type) == "":
		return &ValidationError{Field: "type", Message: "type is required"}
	case strings.TrimSpace(req.Value) == "":
		return &ValidationError{Field: "value", Message: "value is required"}
	case strings.TrimSpace(req.Reason) == "":
		return &ValidationError{Field: "reason", Message: "reason is required"}
	}
	return nil
}
