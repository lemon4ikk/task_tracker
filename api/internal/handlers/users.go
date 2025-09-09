package handlers

import (
	"api/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
)

type RegisterUserParams struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (u *UserHandler) RegisterUser(c echo.Context) error {
	req := new(RegisterUserParams)

	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный JSON"})
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name, Email и Password не могут быть пустыми"})
	}

	user, err := u.service.GetUserByCred(req.Email)
	if err != nil && err.Error() != "user not found" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Ошибка при проверке пользователя"})
	}
	if user != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Email уже зарегистрирован"})
	}

	ctx := c.Request().Context()
	tokenString, err := u.service.RegisterUser(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Ошибка при регистрации пользователя"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"access_token": tokenString,
		"name":         req.Name,
		"email":        req.Email,
	})
}

func (u *UserHandler) GetCurrentUser(c echo.Context) error {
	claimsIface := c.Get("user")
	if claimsIface == nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "не авторизован"})
	}

	claims, ok := claimsIface.(jwt.MapClaims)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid claims"})
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid sub claim"})
	}
	userID, err := strconv.Atoi(sub)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
	}

	user, err := u.service.GetUser(c.Request().Context(), userID)
	if err != nil {
		if errors.Is(err, errors.New("user not found")) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get user"})
	}

	return c.JSON(http.StatusOK, user)
}

func (u *UserHandler) LoginUser(c echo.Context) error {
	req := new(LoginUserParams)

	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный JSON"})
	}

	if req.Email == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, "Email и Password не могут быть пустыми")
	}

	tokenString, user, err := u.service.LoginUser(req.Email, req.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "Login failed: " + err.Error(),
		})
	}

	c.Response().Header().Set("Authorization", "Bearer "+tokenString)

	return c.JSON(http.StatusOK, map[string]string{
		"access_token": tokenString,
		"name":         user.Name,
		"email":        user.Email,
	})
}
