package usecase

import (
	"app/internal/domain"
	"app/internal/shared"
	"time"

	"github.com/google/uuid"
)

type PlaceOrderInput struct {
	UserID      string
	TotalAmount float64
}

type PlaceOrderOutput struct {
	ID string `json:"id"`
}

type PlaceOrderUseCase struct {
	UserRepo  domain.UserRepository
	OrderRepo domain.OrderRepository
}

func (uc *PlaceOrderUseCase) Execute(input *PlaceOrderInput) *shared.ValidationResultList {
	vr := shared.NewValidationResultList()

	if input == nil {
		vr.AddError("input", 400001)
		return vr
	}

	if input.UserID == "" {
		vr.AddError("input.user_id", 422008)
	}

	var userID uuid.UUID
	var err error

	if shared.IsValidUUID4(input.UserID) {
		userID, err = uuid.Parse(input.UserID)
		if err != nil {
			vr.AddError("input.user_id", 422009)
		}
	} else {
		vr.AddError("input.user_id", 422009)
	}

	if userID != uuid.Nil {
		user, _ := uc.UserRepo.GetByID(userID.String())
		if user == nil {
			vr.AddError("input.user_id", 404001)
		}
	}

	if input.TotalAmount < 0 {
		vr.AddError("input.total_amount", 422010)
	}

	if !vr.IsValid() {
		return vr
	}

	newOrder := &domain.Order{
		UserID:      userID.String(),
		TotalAmount: input.TotalAmount,
		CreatedAt:   time.Now().UTC(),
	}

	uc.OrderRepo.Add(newOrder)

	output := PlaceOrderOutput{ID: newOrder.ID}
	vr.SetResult(output)

	return vr
}
