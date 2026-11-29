package service

import (
	"context"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

type UserService interface {
	List(ctx context.Context, q model.ListQuery) ([]model.UserResponse, int, *helper.AppError)
	UpdateStatus(ctx context.Context, id int, isActive bool) *helper.AppError
	UpdateRole(ctx context.Context, id int, role string) *helper.AppError
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

var validRoles = map[string]bool{"admin": true, "owner": true, "tenant": true}

func (s *userService) List(ctx context.Context, q model.ListQuery) ([]model.UserResponse, int, *helper.AppError) {
	users, total, err := s.userRepo.FindAll(ctx, q)
	if err != nil {
		return nil, 0, helper.ErrInternal("gagal mengambil daftar user")
	}

	resp := make([]model.UserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, u.ToResponse())
	}

	return resp, total, nil
}

func (s *userService) UpdateStatus(ctx context.Context, id int, isActive bool) *helper.AppError {
	if err := s.userRepo.UpdateStatus(ctx, id, isActive); err != nil {
		if err == repository.ErrNotFound {
			return helper.ErrNotFound("user tidak ditemukan")
		}
		return helper.ErrInternal("gagal mengubah status user")
	}
	return nil
}

func (s *userService) UpdateRole(ctx context.Context, id int, role string) *helper.AppError {
	if !validRoles[role] {
		return helper.ErrValidation(map[string]string{"role": "role tidak valid"})
	}

	if err := s.userRepo.UpdateRole(ctx, id, role); err != nil {
		if err == repository.ErrNotFound {
			return helper.ErrNotFound("user tidak ditemukan")
		}
		return helper.ErrInternal("gagal mengubah role user")
	}
	return nil
}
