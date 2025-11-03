package usecase

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rakamin-internship/internal/model"
	"strings"
)

type ProvinceCityUseCase struct {
	httpClient *http.Client
	baseUrl string
}

func NewProvinceCityUseCase(baseUrl string) *ProvinceCityUseCase {
	return &ProvinceCityUseCase{
		httpClient: &http.Client{},
		baseUrl: baseUrl,
	}
}

func (c *ProvinceCityUseCase) filterProvinces(provinces []model.ProvinceDataResponse, search string) []model.ProvinceDataResponse {
	if search == "" {
		return provinces
	}

	var filtered []model.ProvinceDataResponse
	searchLower := strings.ToLower(search)

	for _, province := range provinces {
		if strings.Contains(strings.ToLower(province.Name), searchLower) {
			filtered = append(filtered, province)
		}
	}
	return filtered
}

func (c *ProvinceCityUseCase) paginateProvinces(provinces []model.ProvinceDataResponse, page, limit int) []model.ProvinceDataResponse {
	if limit <=0 {
		limit = 10
	}

	if page <= 0 {
		page = 1
	}

	start := (page - 1) * limit
	end := start + limit

	if start >= len(provinces) {
		return []model.ProvinceDataResponse{}
	}
	if end > len(provinces) {
		end = len(provinces)
	}
	return provinces[start:end]

}

func (c *ProvinceCityUseCase) GetListProvinces(request *model.ProvinceListRequest) ([]model.ProvinceDataResponse, error) {
	resp, err := c.httpClient.Get(c.baseUrl + "/provinces.json")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch provinces: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("province not found: %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var provinces []model.ProvinceDataResponse

	if err := json.NewDecoder(resp.Body).Decode(&provinces); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	filtered := c.filterProvinces(provinces, request.Search)
	paginated := c.paginateProvinces(filtered, request.Page, request.Limit)

	return paginated, nil
}

func (c *ProvinceCityUseCase) GetListCity(request *model.CityListRequest) ([]model.CityDataResponse, error) {
	url := fmt.Sprintf("%s/regencies/%s.json", c.baseUrl, request.ProvinceID)
	resp, err := c.httpClient.Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch cities: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("city not found: %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var city []model.CityDataResponse
	if err:= json.NewDecoder(resp.Body).Decode(&city); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return city, nil
}

func (c *ProvinceCityUseCase) GetDetailProvince(request *model.ProvinceDetailRequest) (*model.ProvinceDataResponse, error) {
	url := fmt.Sprintf("%s/province/%s.json", c.baseUrl, request.ProvinceID)
	resp, err := c.httpClient.Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch province detail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("province detail not found: %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var province *model.ProvinceDataResponse
	if err := json.NewDecoder(resp.Body).Decode(&province); err != nil {
		return nil, fmt.Errorf("failed to decode province detail: %w", err)
	}

	return province, nil
}

func (c *ProvinceCityUseCase) GetDetailCity(request *model.CityDetailRequest) (*model.CityDataResponse, error) {
	url := fmt.Sprintf("%s/regency/%s.json", c.baseUrl, request.CityID)
	resp, err := c.httpClient.Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch city detail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("city detail not found: %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var city *model.CityDataResponse
	if err := json.NewDecoder(resp.Body).Decode(&city); err != nil {
		return nil, fmt.Errorf("failed to decode city detail: %w", err)
	}

	return city, nil
}
