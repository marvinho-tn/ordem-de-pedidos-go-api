package usecase

import (
	"app/internal/domain"
	"app/internal/shared"
)

type GetUserByEmailOutput struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type GetUserByEmailUseCase struct {
	UserRepo domain.UserRepository
}

func (uc *GetUserByEmailUseCase) Execute(email string) *shared.ValidationResultList {
	vr := shared.NewValidationResultList()

	if email == "" {
		vr.AddError("email", 422003)
	} else if !shared.IsValidEmail(email) {
		vr.AddError("input.email", 422004)
	}

	if !vr.IsValid() {
		return vr
	}

	user, _ := uc.UserRepo.GetByEmail(email)

	if user == nil {
		vr.AddError("email", 404002)
	}

	if !vr.IsValid() {
		return vr
	}

	output := GetUserByEmailOutput{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	vr.SetResult(output)

	return vr
}
