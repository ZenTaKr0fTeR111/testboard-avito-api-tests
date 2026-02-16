package photos

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/photos"
	"api-tests-template/internal/utils"

	adsHelper "api-tests-template/internal/helpers/ads-helper"
	advertModels "api-tests-template/internal/models/advertisement"
	authModels "api-tests-template/internal/models/auth"

	base "api-tests-template/tests"
)

type TestSuite struct {
	suite.Suite
	loginData authModels.LoginOkResponse
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()

	base.Precondition("Авторизация пользователя с кредами из переменных окружения и получение его параметров")
	s.loginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
}

func (s *TestSuite) TearDownTest() {
	base.TearDownSuite()
}

// Positive: Проверяем доступность фото по ручке /advertisements/{id}/photos
func (s *TestSuite) TestGetAdvertisementsPhotos() {
	// создаём объявление
	ad := adsHelper.PrepareAdsForTest(s.T(), s.loginData.Token, 1)[0]
	adID := ad.Id
	createdPhotos := ad.Photos

	require.NotEmpty(s.T(), adID)
	require.NotEmpty(s.T(), createdPhotos)

	var receivedPhotos []advertModels.AdPhoto

	s.Run("Запрашиваем список фото объявления", func() {
		receivedPhotos = photos.GetAdvertisementPhotosParsed(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusOK,
		)
	})

	s.Run("Сравниваем пришедший список фото с создаваемым", func() {
		require.Equal(s.T(), len(createdPhotos), len(receivedPhotos))

		for i := range createdPhotos {
			require.Equal(
				s.T(),
				createdPhotos[i].Id,
				receivedPhotos[i].Id,
				"id фото не совпадают",
			)
			require.Equal(
				s.T(),
				createdPhotos[i].URL,
				receivedPhotos[i].URL,
				"url фото не совпадают",
			)
		}
	})
}

// Negative: Попытка получения фото по id неверного формата
func (s *TestSuite) TestGetAdvertisementsPhotosByInvalidId() {
	var resp []byte

	s.Run("Запрашиваем фото по несуществующему id", func() {
		resp = photos.GetAdvertisementPhotos(
			s.T(),
			s.loginData.Token,
			utils.RandomString(5),
			http.StatusBadRequest,
		)
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "Invalid advertisement ID format", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "Advertisement ID must be a valid UUID", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})
}
