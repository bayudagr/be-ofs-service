package auth

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/bayudagr/be-ofs-service/modules/auth/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repository Repository
}

func NewService(repo Repository) Service {
	return &service{
		repository: repo,
	}
}

func (s service) CheckAuth(ctx context.Context, param request.RequestPayload) (output model.LoginResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetUserCredentialPayload)

	result, err := s.repository.GetUserCredential(ctx, param, db)
	if err != nil {
		output.Authorized = false
		return output, err
	}
	if len(result) == 0 {
		output.Authorized = false
		return output, errors.New("invalid credentials")
	}

	dataUser := result[0]
	err = bcrypt.CompareHashAndPassword([]byte(dataUser.UserPassword), []byte(dataBody.UserPassword))
	if err != nil {
		output.Authorized = false
		return output, errors.New("invalid credentials")
	}

	// tokenString, err := createToken(dataUser.UserName)

	// if err != nil {
	// 	output.Authorized = false
	// 	return output, errors.New("failed to create token")
	// }

	output.Authorized = true
	output.UserName = dataUser.UserName
	output.NickName = dataUser.UserName

	return output, err
}

func createToken(username string) (string, error) {
	secretKey := []byte(os.Getenv("JWT_SECRET"))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"username": username,
			"exp":      time.Now().Add(time.Hour * 24).Unix(),
		})

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
