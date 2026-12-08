package service

import (
	"context"
	"errors"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
)

type fakeRentalStore struct {
	room               *model.Room
	rentals            map[int]*model.Rental
	logs               []model.RentalLog
	outboxes           []model.Outbox
	activeCount        int
	hasOverlap         bool
	pendingOverlapping []model.Rental
	nextRentalID       int
}

func newFakeRentalStore() *fakeRentalStore {
	return &fakeRentalStore{
		room: &model.Room{
			ID:            1,
			OwnerID:       10,
			PricePerMonth: 500000,
			IsActive:      true,
		},
		rentals:      make(map[int]*model.Rental),
		nextRentalID: 1,
	}
}

// Fake Room Repository

type fakeRoomRepository struct {
	store *fakeRentalStore
}

func (f *fakeRoomRepository) WithTx(
	ctx context.Context,
	fn func(repository.DBTX) error,
) error {
	return fn(nil)
}

func (f *fakeRoomRepository) Create(context.Context, *model.Room) (*model.Room, error) {
	return nil, nil
}

func (f *fakeRoomRepository) FindByID(context.Context, int) (*model.Room, error) {
	return f.store.room, nil
}

func (f *fakeRoomRepository) FindAll(context.Context, model.RoomListQuery) ([]model.Room, int, error) {
	return nil, 0, nil
}

func (f *fakeRoomRepository) FindCursor(context.Context, model.RoomListQuery) ([]model.Room, string, error) {
	return nil, "", nil
}

func (f *fakeRoomRepository) Update(context.Context, *model.Room) error {
	return nil
}

func (f *fakeRoomRepository) Delete(context.Context, int) error {
	return nil
}

func (f *fakeRoomRepository) LockByID(
	context.Context,
	repository.DBTX,
	int,
) (*model.Room, error) {
	return f.store.room, nil
}

func (f *fakeRoomRepository) FindAvailable(
	context.Context,
	time.Time,
	time.Time,
	model.RoomListQuery,
) ([]model.Room, error) {
	return nil, nil
}

func (f *fakeRoomRepository) HasActiveRentals(context.Context, int) (bool, error) {
	return false, nil
}

// Fake Rental Repository

type fakeRentalRepository struct {
	store *fakeRentalStore
}

func (f *fakeRentalRepository) WithTx(repository.DBTX) repository.RentalRepository {
	return f
}

func (f *fakeRentalRepository) Create(
	_ context.Context,
	rental *model.Rental,
) (*model.Rental, error) {
	rental.ID = f.store.nextRentalID
	f.store.nextRentalID++
	f.store.rentals[rental.ID] = rental
	return rental, nil
}

func (f *fakeRentalRepository) FindByID(
	_ context.Context,
	id int,
) (*model.Rental, error) {
	rental, ok := f.store.rentals[id]
	if !ok {
		return nil, errors.New("rental not found")
	}
	return rental, nil
}

func (f *fakeRentalRepository) LockByID(
	ctx context.Context,
	id int,
) (*model.Rental, error) {
	return f.FindByID(ctx, id)
}

func (f *fakeRentalRepository) FindByTenant(
	context.Context,
	int,
	model.RentalListQuery,
) ([]model.Rental, int, error) {
	return nil, 0, nil
}

func (f *fakeRentalRepository) FindByOwner(
	context.Context,
	int,
	model.RentalListQuery,
) ([]model.Rental, int, error) {
	return nil, 0, nil
}

func (f *fakeRentalRepository) UpdateStatus(
	_ context.Context,
	id int,
	status string,
) error {
	rental, ok := f.store.rentals[id]
	if !ok {
		return errors.New("rental not found")
	}
	rental.Status = status
	return nil
}

func (f *fakeRentalRepository) HasOverlap(
	context.Context,
	int,
	time.Time,
	time.Time,
) (bool, error) {
	return f.store.hasOverlap, nil
}

func (f *fakeRentalRepository) CountActiveByTenant(
	context.Context,
	int,
) (int, error) {
	return f.store.activeCount, nil
}

func (f *fakeRentalRepository) ListPendingOverlapping(
	context.Context,
	int,
	time.Time,
	time.Time,
) ([]model.Rental, error) {
	return f.store.pendingOverlapping, nil
}

func (f *fakeRentalRepository) HasCompletedRental(
	context.Context,
	int,
	int,
) (bool, error) {
	return false, nil
}

func (f *fakeRentalRepository) LockTenant(context.Context, int) error {
	return nil
}

// Fake Rental Log Repository

type fakeRentalLogRepository struct {
	store *fakeRentalStore
}

func (f *fakeRentalLogRepository) WithTx(repository.DBTX) repository.RentalLogRepository {
	return f
}

func (f *fakeRentalLogRepository) Insert(
	_ context.Context,
	log *model.RentalLog,
) error {
	f.store.logs = append(f.store.logs, *log)
	return nil
}

func (f *fakeRentalLogRepository) FindByRental(
	context.Context,
	int,
) ([]model.RentalLog, error) {
	return f.store.logs, nil
}

// Fake Outbox Repository

type fakeOutboxRepository struct {
	store *fakeRentalStore
}

func (f *fakeOutboxRepository) WithTx(repository.DBTX) repository.OutboxRepository {
	return f
}

func (f *fakeOutboxRepository) Insert(
	_ context.Context,
	outbox *model.Outbox,
) (*model.Outbox, error) {
	f.store.outboxes = append(f.store.outboxes, *outbox)
	return outbox, nil
}

func (f *fakeOutboxRepository) FetchUnrelayed(
	context.Context,
	int,
) ([]model.Outbox, error) {
	return f.store.outboxes, nil
}

func (f *fakeOutboxRepository) MarkRelayed(context.Context, int) error {
	return nil
}
