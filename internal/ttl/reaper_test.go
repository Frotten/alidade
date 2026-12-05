package ttl

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestExpired(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		ann  map[string]string
		want bool
	}{
		{name: "no annotation", ann: nil, want: false},
		{name: "future", ann: map[string]string{ExpiresAtAnnotation: "2026-12-06T00:00:00Z"}, want: false},
		{name: "past", ann: map[string]string{ExpiresAtAnnotation: "2026-12-04T00:00:00Z"}, want: true},
		{name: "exactly now", ann: map[string]string{ExpiresAtAnnotation: "2026-12-05T12:00:00Z"}, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			obj := &metav1.ObjectMeta{Annotations: tc.ann}
			got, err := Expired(obj, now)
			if err != nil {
				t.Fatalf("Expired: %v", err)
			}
			if got != tc.want {
				t.Fatalf("Expired = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExpiredRejectsBadTimestamp(t *testing.T) {
	obj := &metav1.ObjectMeta{Annotations: map[string]string{ExpiresAtAnnotation: "tomorrow"}}
	if _, err := Expired(obj, time.Now()); err == nil {
		t.Fatal("expected error for malformed timestamp")
	}
}
