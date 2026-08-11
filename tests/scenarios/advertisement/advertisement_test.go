package advertisement

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/auth"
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

// Positive: Добавление объявления со всеми возможными параметрами
func (s *TestSuite) TestCreateAdvertisementWithAllParams() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление со всеми возможными параметрами", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
				utils.GetTestDataFile("testPhoto2.webp"),
			},
		}
	})

	var resp advertModels.AdResponse
	var adID string

	s.Run("Проверяем статус ответа и получаем id созданного объявления", func() {
		resp = advertisement.CreateAndParseAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusCreated,
		)

		adID = resp.Id
	})

	s.Run("Сверяем данные созданного объявления", func() {
		require.NotEmpty(s.T(), adID)
		require.Equal(s.T(), *req.Title, resp.Title)
		require.Equal(s.T(), *req.Description, resp.Description)
		require.Equal(s.T(), utils.Atoi(*req.Price), resp.Price)
		require.Equal(s.T(), utils.Atoi(*req.Quantity), resp.Quantity)
		require.Equal(s.T(), len(req.PhotoPaths), len(resp.Photos))
	})

	// удаляем созданное объявление
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusNoContent,
		)
	})
}

// Positive: Добавление объявления без необязательных параметров
func (s *TestSuite) TestCreateAdvertisementWithoutOptionalParams() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление без необязательных параметров", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp advertModels.AdResponse
	var adID string

	s.Run("Проверяем статус ответа и получаем id созданного объявления", func() {
		resp = advertisement.CreateAndParseAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusCreated,
		)

		adID = resp.Id
	})

	s.Run("Сверяем данные созданного объявления", func() {
		require.NotEmpty(s.T(), adID)
		require.Equal(s.T(), *req.Title, resp.Title)
		require.Equal(s.T(), *req.Description, resp.Description)
		require.Equal(s.T(), 0, resp.Price)
		require.Equal(s.T(), 0, resp.Quantity)
		require.Equal(s.T(), len(req.PhotoPaths), len(resp.Photos))
	})

	// удаляем созданное объявление
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusNoContent,
		)
	})
}

// Positive: Добавление объявления с несколькими фото
func (s *TestSuite) TestCreateAdvertisementWithMultiplePhotos() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с 3 фото", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
				utils.GetTestDataFile("testPhoto2.webp"),
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp advertModels.AdResponse
	var adID string

	s.Run("Проверяем статус ответа и получаем id созданного объявления", func() {
		resp = advertisement.CreateAndParseAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusCreated,
		)

		adID = resp.Id
	})

	s.Run("Сверяем данные созданного объявления", func() {
		require.NotEmpty(s.T(), adID)
		require.Equal(s.T(), *req.Title, resp.Title)
		require.Equal(s.T(), *req.Description, resp.Description)
		require.Equal(s.T(), 0, resp.Price)
		require.Equal(s.T(), 0, resp.Quantity)
		require.Equal(s.T(), len(req.PhotoPaths), len(resp.Photos))
	})

	// удаляем созданное объявление
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusNoContent,
		)
	})
}

// Positive: Проверяем доступность объявления через ручку GET /advertisement
func (s *TestSuite) TestGetAdvertisementById() {
	// создаем объявление для теста
	createdAd := adsHelper.PrepareAdsForTest(s.T(), s.loginData.Token, 1)[0]
	adID := createdAd.Id

	require.NotEmpty(s.T(), adID)

	var resp advertModels.AdResponse
	s.Run("Получаем объявление по id", func() {
		resp = advertisement.GetAdvertisementByID(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusOK,
		)
	})

	s.Run("Сверяем данные созданного и полученного объявлений", func() {
		require.NotEmpty(s.T(), adID)
		require.Equal(s.T(), createdAd.Title, resp.Title)
		require.Equal(s.T(), createdAd.Description, resp.Description)
		require.Equal(s.T(), createdAd.Price, resp.Price)
		require.Equal(s.T(), createdAd.Quantity, resp.Quantity)
		require.Equal(s.T(), len(createdAd.Photos), len(resp.Photos))
	})
}

// Positive: Проверяем доступность объявления в поиске по названию
func (s *TestSuite) TestSearchAdvertisementByTitle() {
	var ad advertModels.AdResponse
	var adID string

	s.Run("Создаём объявление для теста", func() {
		req := advertModels.CreateAdRequest{
			Title:       utils.PtrString("Unique Test Ad" + utils.RandomString(7)),
			Description: utils.PtrString("Описание"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}

		ad = advertisement.CreateAndParseAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusCreated,
		)

		adID = ad.Id
		require.NotEmpty(s.T(), adID)
	})

	var resp advertModels.SearchResponse
	s.Run("Смотрим, что поиск возвращает не пустой ответ", func() {
		resp = advertisement.SearchAdvertisements(
			s.T(),
			s.loginData.Token,
			ad.Title,
			http.StatusOK,
		)

		require.NotEmpty(s.T(), resp.Items, "Поиск должен вернуть хотя бы одно объявление")
	})

	s.Run("Проверяем, что выдача содержит наше объявление", func() {
		found := false
		for _, item := range resp.Items {
			isMatch := item.Id == adID &&
				item.Title == ad.Title &&
				item.Description == ad.Description &&
				item.Price == ad.Price &&
				item.Quantity == ad.Quantity &&
				len(item.Photos) == len(ad.Photos)

			if isMatch {
				found = true
				break
			}
		}

		require.True(s.T(), found, "Объявление не найдено в поиске по названию")
	})

	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusNoContent,
		)
	})
}

// Negative: Попытка публикации объявления без авторизации
func (s *TestSuite) TestCreateAdvertisementWithoutAuth() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление со всеми возможными параметрами", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			"",
			req,
			http.StatusUnauthorized,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "unauthorized", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "Authorization header required", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с пустым названием
func (s *TestSuite) TestCreateAdvertisementWithEmptyName() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с пустым названием", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString(""),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "title is required", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с пустым описанием
func (s *TestSuite) TestCreateAdvertisementWithEmptyDescription() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с пустым описанием", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString(""),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "description is required", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с текстовым значением цены
func (s *TestSuite) TestCreateAdvertisementWithStringPrice() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с текстовым значением цены", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("one"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "invalid price format", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с текстовым значением количества
func (s *TestSuite) TestCreateAdvertisementWithStringQuantity() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с текстовым значением количества", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("one"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "invalid quantity format", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления без фото
func (s *TestSuite) TestCreateAdvertisementWithoutPhotos() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление без фото", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "at least 1 photo is required", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с 3+ фото
func (s *TestSuite) TestCreateAdvertisementWithExessivePhotos() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с 3+ фото", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
				utils.GetTestDataFile("testPhoto2.webp"),
				utils.GetTestDataFile("testPhoto1.webp"),
				utils.GetTestDataFile("testPhoto2.webp"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusBadRequest,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "invalid_request", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "maximum 3 photos allowed", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}

// Negative: Попытка добавления объявления с фото неподходящего формата
func (s *TestSuite) TestCreateAdvertisementWithInappropriatePhotoFormat() {
	var req advertModels.CreateAdRequest
	s.Run("Создаем объявление с фото непринимаемого формата", func() {
		req = advertModels.CreateAdRequest{
			Title:       utils.PtrString("Test Ad"),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto3.tiff"),
			},
		}
	})

	var resp []byte
	var adID string

	s.Run("Публикуем объявление и получаем ответ", func() {
		resp = advertisement.CreateAdvertisement(
			s.T(),
			s.loginData.Token,
			req,
			http.StatusInternalServerError,
		)

		adID = gjson.GetBytes(resp, "id").String()
		require.Empty(s.T(), adID, "ID объявления не должен существовать при ошибке")
	})

	s.Run("Проверяем корректность сообщения об ошибке", func() {
		require.Equal(s.T(), "internal_error", gjson.GetBytes(resp, "error").String(),
			"Некорректное значение поля error")
		require.Equal(s.T(), "Failed to create advertisement with photos", gjson.GetBytes(resp, "message").String(),
			"Некорректное значение поля message")
	})

	// если объявление все же создалось - удаляем
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(
			s.T(),
			s.loginData.Token,
			adID,
			http.StatusBadRequest,
		)
	})
}
