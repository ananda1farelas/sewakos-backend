package service

import (
	"context"
	"errors"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

type RoomService struct{ repo repository.RoomRepository }

func NewRoomService(repo repository.RoomRepository) *RoomService { return &RoomService{repo: repo} }
func (s *RoomService) List(ctx context.Context, q model.RoomListQuery) ([]model.Room, int, error) {
	return s.repo.FindAll(ctx, q)
}
func (s *RoomService) Get(ctx context.Context, id int) (*model.Room, error) {
	return s.repo.FindByID(ctx, id)
}
func (s *RoomService) Create(ctx context.Context, ownerID int, req model.RoomCreateRequest) (*model.Room, error) {
	v := &model.Room{OwnerID: ownerID, Code: req.Code, Name: req.Name, Address: req.Address, GenderType: req.GenderType, PricePerMonth: req.PricePerMonth, Facilities: req.Facilities, IsActive: true}
	if err := ValidateRoom(v); err != nil {
		return nil, helper.ErrValidation(map[string]string{"room": "data kamar tidak valid"})
	}
	out, err := s.repo.Create(ctx, v)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil, helper.ErrConflict("kode kamar sudah digunakan")
	}
	return out, err
}
func (s *RoomService) Replace(ctx context.Context, ownerID, id int, req model.RoomReplaceRequest) error {
	v, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if v.OwnerID != ownerID {
		return helper.ErrForbidden("kamar bukan milik Anda")
	}
	v.Name = req.Name
	v.Address = req.Address
	v.GenderType = req.GenderType
	v.PricePerMonth = req.PricePerMonth
	v.Facilities = req.Facilities
	v.IsActive = req.IsActive
	if err = ValidateRoom(v); err != nil {
		return helper.ErrValidation(nil)
	}
	v.Version = req.Version
	err = s.repo.Update(ctx, v)
	if errors.Is(err, repository.ErrVersionConflict) {
		return helper.ErrConflict("data kamar telah berubah, muat ulang data")
	}
	return err
}
func (s *RoomService) Delete(ctx context.Context, ownerID, id int) error {
	v, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if v.OwnerID != ownerID {
		return helper.ErrForbidden("kamar bukan milik Anda")
	}
	active, err := s.repo.HasActiveRentals(ctx, id)
	if err != nil {
		return err
	}
	if !CanDeleteRoom(active) {
		return helper.ErrConflict("kamar tidak dapat dihapus karena memiliki sewa aktif")
	}
	return s.repo.Delete(ctx, id)
}
