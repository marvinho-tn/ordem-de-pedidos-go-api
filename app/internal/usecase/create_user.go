package usecase

import (
	"app/internal/domain"
	"app/internal/shared"
	"time"
)

type CreateUserInput struct {
	Name     string
	Email    string
	Password string
}

type CreateUserOutput struct {
	ID string `json:"id"`
}

type CreateUserUseCase struct {
	UserRepo domain.UserRepository
}

func (uc *CreateUserUseCase) Execute(input *CreateUserInput) *shared.ValidationResultList {
	vr := shared.NewValidationResultList()

	if input == nil {
		vr.AddError("input", 400001)
		return vr
	}

	if input.Name == "" {
		vr.AddError("input.name", 422002)
	}

	if input.Email == "" {
		vr.AddError("input.email", 422003)
	} else if !shared.IsValidEmail(input.Email) {
		vr.AddError("input.email", 422004)
	}

	user, _ := uc.UserRepo.GetByEmail(input.Email)
	if user != nil {
		vr.AddError("input.email", 422005)
	}

	if input.Password == "" {
		vr.AddError("input.password", 422006)
	} else if !shared.IsValidPassword(input.Password) {
		vr.AddError("input.password", 422007)
	}

	if !vr.IsValid() {
		return vr
	}

	newUser := &domain.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: shared.HashPassword(input.Password),
		CreatedAt:    time.Now().UTC(),
	}

	uc.UserRepo.Add(newUser)

	output := CreateUserOutput{ID: newUser.ID}
	vr.SetResult(output)

	return vr
}
