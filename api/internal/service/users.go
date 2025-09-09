package service

import (
	"api/internal/repo"
	"api/internal/templates"
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

var secretKey = os.Getenv("JWT_SECRET_KEY")

var ErrPasswordHash = errors.New("ошибка хэширования пароля")
var ErrGenerateToken = errors.New("ошибка генерации токена")
var ErrInvalidCreds = errors.New("invalid email or password")

type Email struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	To      string `json:"to"`
}

type UserService struct {
	repo  repo.UserRepository
	email EmailService
}

func NewUserService(repo repo.UserRepository, email EmailService) *UserService {
	return &UserService{
		repo:  repo,
		email: email,
	}
}

func (u *UserService) GetUser(ctx context.Context, id int) (*templates.User, error) {
	user, err := u.repo.GetUser(ctx, id)

	return user, err
}

func (ur *UserService) GetUserByCred(email string) (*templates.User, error) {
	user, err := ur.repo.GetUserByCred(email)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserService) RegisterUser(ctx context.Context, name, email, passwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwd), bcrypt.DefaultCost)
	if err != nil {
		return "", ErrPasswordHash
	}

	id, err := u.repo.RegisterUser(name, email, hash)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"sub":  strconv.Itoa(id),
		"name": name,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", ErrGenerateToken
	}

	emailMsg := &Email{
		Subject: "Вход",
		Body:    "Вы вошли в аккаунт.",
		To:      email,
	}

	err = u.email.SendEmail(ctx, emailMsg)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (u *UserService) LoginUser(email string, pass string) (string, *templates.User, error) {
	user, err := u.repo.GetUserByCred(email)
	if err != nil {
		return "", nil, err
	}

	claims := jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", nil, ErrGenerateToken
	}

	if err := bcrypt.CompareHashAndPassword(user.Password, []byte(pass)); err != nil {
		return "", nil, ErrInvalidCreds
	}

	return tokenString, user, nil
}
