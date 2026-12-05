// Package ttl implements opt-in namespace expiry.
package ttl

import (
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ExpiresAtAnnotation marks a namespace for reaping. The value is RFC3339.
const ExpiresAtAnnotation = "alidade.io/expires-at"

// OwnerAnnotation records who owns an ephemeral namespace.
const OwnerAnnotation = "alidade.io/owner"

// Expired reports whether the object's TTL has passed. Objects without the
// annotation are never considered expired.
func Expired(obj metav1.Object, now time.Time) (bool, error) {
	raw := obj.GetAnnotations()[ExpiresAtAnnotation]
	if raw == "" {
		return false, nil
	}
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", ExpiresAtAnnotation, err)
	}
	return !now.Before(ts), nil
}
