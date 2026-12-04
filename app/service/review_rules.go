package service

import "errors"

var ErrInvalidRating = errors.New("rating harus antara 1 sampai 5")

func ValidateReviewRating(rating int) error {
	if rating < 1 || rating > 5 {
		return ErrInvalidRating
	}
	return nil
}
func CanCreateReview(hasCompletedRental bool) bool { return hasCompletedRental }
func CanReplyReview(isRoomOwner bool) bool         { return isRoomOwner }
