package usecase

import (
	"auth/model"
	"auth/repository"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Register(username, password string) error
	Login(username, password string) (*model.User, error)
}

type authUsecase struct {
	repo repository.UserRepository
}

func NewAuthUsecase(r repository.UserRepository) AuthUsecase {
	return &authUsecase{repo: r}
}

func (uc *authUsecase) Register(username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return uc.repo.Create(username, string(hash))
}

func (uc *authUsecase) Login(username, password string) (*model.User, error) {
	user, err := uc.repo.FindByUsername(username)
	if err != nil {
		fmt.Println("❌ ไม่พบผู้ใช้:", username)
		return nil, err
	}
	fmt.Println("🔐 [DEBUG] password input :", password)
	fmt.Println("🔐 [DEBUG] password hashed:", user.Password)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		fmt.Println("❌ รหัสผ่านไม่ตรง:", err)
		return nil, errors.New("invalid password")
	}

	fmt.Println("✅ รหัสผ่านถูกต้อง")
	return user, nil
}

// 	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
// 		return nil, errors.New("invalid password")
// 	}
// 	return user, nil
// }
