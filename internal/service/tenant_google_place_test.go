package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/eandstravel/tenantcore/pkg/apierr"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type fakePlaceStore struct {
	saved  string
	called bool
	err    error
}

func (f *fakePlaceStore) UpdateGooglePlace(_ context.Context, _ primitive.ObjectID, p string) error {
	f.called, f.saved = true, p
	return f.err
}

func TestSetGooglePlaceValidation(t *testing.T) {
	cases := []struct {
		name, in, saved string
		ok              bool
	}{
		{"valid", "ChIJN1t_tDeuEmsRUsoyG83frY4", "ChIJN1t_tDeuEmsRUsoyG83frY4", true},
		{"trimmed", "  ChIJN1t_tDeuEmsRUsoyG83frY4 ", "ChIJN1t_tDeuEmsRUsoyG83frY4", true},
		{"empty clears", "", "", true},
		{"blank clears", "   ", "", true},
		{"min length", strings.Repeat("a", 10), strings.Repeat("a", 10), true},
		{"max length", strings.Repeat("a", 200), strings.Repeat("a", 200), true},
		{"bad chars", "ChIJ N1t/tDeuEmsRU", "", false},
		{"url", "https://maps.google.com/x", "", false},
		{"too short", strings.Repeat("a", 9), "", false},
		{"too long", strings.Repeat("a", 201), "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := &fakePlaceStore{}
			err := setGooglePlace(context.Background(), st, primitive.NewObjectID(), c.in)
			if c.ok {
				if err != nil || !st.called || st.saved != c.saved {
					t.Fatalf("err=%v called=%v saved=%q", err, st.called, st.saved)
				}
				return
			}
			var ae *apierr.APIError
			if !errors.As(err, &ae) || ae.HTTPStatus != 400 {
				t.Fatalf("want 400, got %v", err)
			}
			if st.called {
				t.Fatal("store must not be called on invalid input")
			}
		})
	}
}

func TestSetGooglePlaceUnknownTenantIs404(t *testing.T) {
	st := &fakePlaceStore{err: mongo.ErrNoDocuments}
	err := setGooglePlace(context.Background(), st, primitive.NewObjectID(), "ChIJN1t_tDeuEmsRUsoyG83frY4")
	var ae *apierr.APIError
	if !errors.As(err, &ae) || ae.HTTPStatus != 404 {
		t.Fatalf("want 404, got %v", err)
	}
}

func TestSetGooglePlaceStoreFailureIs500(t *testing.T) {
	st := &fakePlaceStore{err: errors.New("boom")}
	err := setGooglePlace(context.Background(), st, primitive.NewObjectID(), "")
	var ae *apierr.APIError
	if !errors.As(err, &ae) || ae.HTTPStatus != 500 {
		t.Fatalf("want 500, got %v", err)
	}
}

func TestResolveByAPIKeyCarriesGooglePlaceID(t *testing.T) {
	tenant := activeTenant()
	svc := resolveFixture(tenant, "test-key-1")

	got, err := svc.ResolveByAPIKey(context.Background(), "test-key-1")
	if err != nil || got.GooglePlaceID != "" {
		t.Fatalf("unset: %v %q", err, got.GooglePlaceID)
	}
	if b, _ := json.Marshal(got); strings.Contains(string(b), "google_place_id") {
		t.Errorf("empty value must be omitted: %s", b)
	}

	tenant.GooglePlaceID = "ChIJN1t_tDeuEmsRUsoyG83frY4"
	got, err = svc.ResolveByAPIKey(context.Background(), "test-key-1")
	if err != nil || got.GooglePlaceID != tenant.GooglePlaceID {
		t.Fatalf("set: %v %q", err, got.GooglePlaceID)
	}
	if b, _ := json.Marshal(got); !strings.Contains(string(b), `"google_place_id":"ChIJN1t_tDeuEmsRUsoyG83frY4"`) {
		t.Errorf("missing on the wire: %s", b)
	}
}
