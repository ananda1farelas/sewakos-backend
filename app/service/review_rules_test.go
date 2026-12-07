package service

import "testing"

func TestValidateReviewRating(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5} {
		if err := ValidateReviewRating(n); err != nil {
			t.Fatalf("rating %d rejected", n)
		}
	}
	for _, n := range []int{0, 6, -1} {
		if ValidateReviewRating(n) == nil {
			t.Fatalf("rating %d accepted", n)
		}
	}
}
func TestReviewAuthorizationRules(t *testing.T) {
	if CanCreateReview(false) || !CanCreateReview(true) {
		t.Fatal("completed rental rule failed")
	}
	if CanReplyReview(false) || !CanReplyReview(true) {
		t.Fatal("owner reply rule failed")
	}
}