package model

type ProvinceDataResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CityDataResponse struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

type ProvinceListRequest struct {
	Limit  int    `query:"limit"`
	Search string `query:"search"`
	Page   int    `query:"page"`
}

type CityListRequest struct {
	ProvinceID string `path:"prov_id"`
}

type ProvinceDetailRequest struct {
	ProvinceID string `path:"prov_id"`
}

type CityDetailRequest struct {
	CityID string `path:"city_id"`
}
