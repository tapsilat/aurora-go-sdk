package aurora

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBlacklistAddSendsEntry(t *testing.T) {
	client, rec, _ := newTestServer(t, http.StatusOK, `{"message":"created"}`)

	err := client.Blacklist.Add(context.Background(), &BlacklistAddRequest{
		Type:   FieldPhone,
		Value:  "+90 555 111 22 33",
		Reason: "merchant closed for fraud",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.method != http.MethodPost || rec.path != "/api/v1/blacklist" {
		t.Fatalf("sent %s %s", rec.method, rec.path)
	}
	want := map[string]any{"type": "phone", "value": "+90 555 111 22 33", "reason": "merchant closed for fraud"}
	for k, v := range want {
		if rec.body[k] != v {
			t.Errorf("body[%s] = %v, want %v", k, rec.body[k], v)
		}
	}
	if len(rec.body) != len(want) {
		t.Errorf("body = %v", rec.body)
	}
}

func TestBlacklistAddReportsExistingEntry(t *testing.T) {
	client, _, _ := newTestServer(t, http.StatusUnprocessableEntity, `{"message":"already exists"}`)

	err := client.Blacklist.Add(context.Background(), &BlacklistAddRequest{Type: FieldPhone, Value: "+905551112233", Reason: "closed"})
	if !errors.Is(err, ErrBlacklistEntryExists) {
		t.Fatalf("err = %v, want ErrBlacklistEntryExists", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "already exists" {
		t.Fatalf("err = %v, want the APIError too", err)
	}
}

func TestBlacklistAddOtherFailureIsNotExisting(t *testing.T) {
	client, _, _ := newTestServer(t, http.StatusBadRequest, `{"message":"invalid type"}`)

	err := client.Blacklist.Add(context.Background(), &BlacklistAddRequest{Type: "nope", Value: "x", Reason: "closed"})
	if err == nil || errors.Is(err, ErrBlacklistEntryExists) {
		t.Fatalf("err = %v", err)
	}
}

func TestBlacklistAddValidatesWithoutSending(t *testing.T) {
	client, _, calls := newTestServer(t, http.StatusOK, `{}`)

	for _, tc := range []struct {
		field string
		req   *BlacklistAddRequest
	}{
		{"request", nil},
		{"type", &BlacklistAddRequest{Value: "x", Reason: "r"}},
		{"value", &BlacklistAddRequest{Type: FieldPhone, Value: "  ", Reason: "r"}},
		{"reason", &BlacklistAddRequest{Type: FieldPhone, Value: "x"}},
	} {
		var verr *ValidationError
		if err := client.Blacklist.Add(context.Background(), tc.req); !errors.As(err, &verr) || verr.Field != tc.field {
			t.Errorf("%s: err = %v", tc.field, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("sent %d requests", calls.Load())
	}
}

func TestBlacklistListSendsFiltersAndReadsPage(t *testing.T) {
	var method, path, rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, rawQuery = r.Method, r.URL.Path, r.URL.RawQuery
		_, _ = w.Write([]byte(`{"page":2,"per_page":50,"total":51,"total_pages":2,"rows":[
			{"id":"bl-1","type":"phone","value":"+905551112233","reason":"closed","organization":"Acme","created_at":"2026-12-11T10:00:00Z"}]}`))
	}))
	t.Cleanup(srv.Close)
	client := NewClient("test-key", WithBaseURL(srv.URL))

	resp, err := client.Blacklist.List(context.Background(), &BlacklistListRequest{Type: FieldPhone, Value: "+90 555", Page: 2, PerPage: 50})
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet || path != "/api/v1/blacklist" {
		t.Fatalf("sent %s %s", method, path)
	}
	if rawQuery != "page=2&per_page=50&type=phone&value=%2B90+555" {
		t.Fatalf("query = %s", rawQuery)
	}
	if resp.Page != 2 || resp.PerPage != 50 || resp.Total != 51 || resp.TotalPages != 2 || len(resp.Entries) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
	if e := resp.Entries[0]; e.ID != "bl-1" || e.Type != "phone" || e.Value != "+905551112233" || e.Reason != "closed" || e.CreatedAt != "2026-12-11T10:00:00Z" {
		t.Fatalf("entry = %+v", e)
	}
}

func TestBlacklistListWithoutFilters(t *testing.T) {
	var rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"page":1,"per_page":10,"total":0,"total_pages":0,"rows":null}`))
	}))
	t.Cleanup(srv.Close)
	client := NewClient("test-key", WithBaseURL(srv.URL))

	resp, err := client.Blacklist.List(context.Background(), nil)
	if err != nil || rawQuery != "" || len(resp.Entries) != 0 {
		t.Fatalf("resp = %+v, query %q, err %v", resp, rawQuery, err)
	}

	var verr *ValidationError
	if _, err := client.Blacklist.List(context.Background(), &BlacklistListRequest{Page: -1}); !errors.As(err, &verr) {
		t.Fatalf("err = %v, want ValidationError", err)
	}
}

func TestBlacklistDelete(t *testing.T) {
	client, rec, calls := newTestServer(t, http.StatusOK, `{"message":"deleted"}`)

	if err := client.Blacklist.Delete(context.Background(), "bl-1"); err != nil {
		t.Fatal(err)
	}
	if rec.method != http.MethodDelete || rec.path != "/api/v1/blacklist/bl-1" {
		t.Fatalf("sent %s %s", rec.method, rec.path)
	}

	var verr *ValidationError
	if err := client.Blacklist.Delete(context.Background(), " "); !errors.As(err, &verr) || verr.Field != "id" {
		t.Fatalf("err = %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("sent %d requests", calls.Load())
	}
}
