package feature_test

import (
	"testing"

	"app/tests"
)

func TestGuestsAreRedirectedToLoginFromHome(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Login")
}
