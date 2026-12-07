package service

import (
	"context"
	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

type CompletedRentalChecker interface {
	HasCompletedRental(context.Context, int, int) (bool, error)
}
type RoomOwnerChecker interface {
	FindByID(context.Context, int) (*model.Room, error)
}
type ReviewService struct {
	reviews repository.ReviewRepository
	rentals CompletedRentalChecker
	rooms   RoomOwnerChecker
}

func NewReviewService(reviews repository.ReviewRepository, rentals CompletedRentalChecker, rooms RoomOwnerChecker) *ReviewService {
	return &ReviewService{reviews: reviews, rentals: rentals, rooms: rooms}
}
func (s *ReviewService) Create(ctx context.Context, roomID, tenantID, rating int, comment string) (*model.Review, error) {
	if ValidateReviewRating(rating) != nil {
		return nil, helper.ErrValidation(map[string]string{"rating": "rating harus antara 1 sampai 5"})
	}
	ok, err := s.rentals.HasCompletedRental(ctx, tenantID, roomID)
	if err != nil {
		return nil, err
	}
	if !CanCreateReview(ok) {
		return nil, helper.ErrForbidden("ulasan hanya dapat dibuat setelah sewa selesai")
	}
	return s.reviews.Create(ctx, &model.Review{RoomID: roomID, TenantID: tenantID, Rating: rating, Comment: comment})
}
func (s *ReviewService) Reply(ctx context.Context, roomID, ownerID int, reviewID, reply string) error {
	room, err := s.rooms.FindByID(ctx, roomID)
	if err != nil {
		return err
	}
	if !CanReplyReview(room.OwnerID == ownerID) {
		return helper.ErrForbidden("hanya pemilik kamar yang dapat membalas ulasan")
	}
	return s.reviews.Reply(ctx, reviewID, reply)
}
