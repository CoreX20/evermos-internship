package model

type TokoResponse struct {
	ID       uint   `json:"id"`
	NamaToko string `json:"nama_toko"`
	UrlFoto  string `json:"url_foto"`
	IdUser   uint   `json:"id_user"`
}

type UpdateTokoRequest struct {
	NamaToko string `json:"nama_toko"`
	UrlFoto  string `json:"photo"`
}

type TokoListRequest struct {
	Limit int    `query:"limit"`
	Nama  string `query:"nama"`
	Page  int    `query:"page"`
}

type TokoListResponse struct {
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
	Data  []TokoResponse `json:"data"`
}
