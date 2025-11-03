package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
	"rakamin-internship/internal/utils"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type TrxUseCase struct {
    TrxRepository        *repository.TrxRepository
    DetailTrxRepository  *repository.DetailTrxRepository
    LogProdukRepository  *repository.LogProdukRepository
    ProdukRepository     *repository.ProdukRepository
    DB                   *gorm.DB
}

func NewTrxUseCase(
    trxRepo *repository.TrxRepository,
    detailRepo *repository.DetailTrxRepository,
    logRepo *repository.LogProdukRepository,
    produkRepo *repository.ProdukRepository,
    db *gorm.DB,
) *TrxUseCase {
    return &TrxUseCase{
        TrxRepository:       trxRepo,
        DetailTrxRepository: detailRepo,
        LogProdukRepository: logRepo,
        ProdukRepository:    produkRepo,
        DB:                  db,
    }
}

func (u *TrxUseCase) CreateTrx(userID uint, req *model.CreateTrxRequest) (*model.TrxResponse, error) {
    if req == nil || len(req.DetailTrx) == 0 {
        return nil, errors.New("items tidak boleh kosong")
    }
    if req.AlamatKirim == 0 || req.MethodBayar == "" {
        return nil, errors.New("alamat_pengiriman dan method_bayar wajib diisi")
    }

    var produkByID = make(map[uint]*entity.Produk)
    var totalHarga int
    var detailResponses []model.TrxDetailItemResponse

    for _, item := range req.DetailTrx {
        if item.ProdukID == 0 || item.Kuantitas <= 0 {
            return nil, errors.New("produk_id dan kuantitas harus valid")
        }
        if _, ok := produkByID[item.ProdukID]; !ok {
            p := new(entity.Produk)
            if err := u.ProdukRepository.FindById(p, item.ProdukID); err != nil {
                return nil, fmt.Errorf("produk id %d tidak ditemukan", item.ProdukID)
            }
            produkByID[item.ProdukID] = p
        }
        p := produkByID[item.ProdukID]
        hargaSatuan, _ := strconv.Atoi(p.HargaKonsumen)
        subtotal := hargaSatuan * item.Kuantitas
        totalHarga += subtotal

        detailResponses = append(detailResponses, model.TrxDetailItemResponse{
            LogProdukID: 0,
            NamaProduk:  p.NamaProduk,
            Slug:        p.Slug,
            Kuantitas:   item.Kuantitas,
            HargaSatuan: hargaSatuan,
            HargaTotal:  subtotal,
        })
    }

    var trxEntity entity.Trx
    var createdAt time.Time

    err := u.DB.Transaction(func(tx *gorm.DB) error {
        kode := utils.GenerateInvoiceCode(userID)
        trx := &entity.Trx{
            IdUser:           userID,
            AlamatPengiriman: req.AlamatKirim,
            HargaTotal:       totalHarga,
            KodeInvoice:      kode,
            MethodBayar:      req.MethodBayar,
        }
        if err := tx.Create(trx).Error; err != nil {
            return err
        }
        trxEntity = *trx
        createdAt = trx.CreatedAt

        for i, item := range req.DetailTrx {
            p := produkByID[item.ProdukID]
            logp := &entity.LogProduk{
                IdProduk:      p.ID,
                NamaProduk:    p.NamaProduk,
                Slug:          p.Slug,
                HargaReseller: p.HargaReseller,
                HargaKonsumen: p.HargaKonsumen,
                Deskripsi:     p.Deskripsi,
                IdToko:        p.IdToko,
                IdCategory:    p.IdCategory,
            }
            if err := tx.Create(logp).Error; err != nil {
                return err
            }

            hargaSatuan, _ := strconv.Atoi(p.HargaKonsumen)
            subtotal := hargaSatuan * item.Kuantitas

            detail := &entity.DetailTrx{
                IdTrx:       trx.ID,
                IdLogProduk: logp.ID,
                IdToko:      p.IdToko,
                Kuantitas:   item.Kuantitas,
                HargaTotal:  subtotal,
            }
            if err := tx.Create(detail).Error; err != nil {
                return err
            }

            detailResponses[i].LogProdukID = logp.ID
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    return &model.TrxResponse{
        ID:          trxEntity.ID,
        KodeInvoice: trxEntity.KodeInvoice,
        HargaTotal:  trxEntity.HargaTotal,
        MethodBayar: trxEntity.MethodBayar,
        CreatedAt:   createdAt,
        Items:       detailResponses,
    }, nil
}

func (u *TrxUseCase) GetMyTrx(userID uint) (*model.TrxListResponse, error) {
    var trxs []entity.Trx
    if err := u.TrxRepository.FindByUserId(&trxs, userID); err != nil {
        return nil, err
    }
    items := make([]model.TrxListItem, 0, len(trxs))
    for _, t := range trxs {
        items = append(items, model.TrxListItem{
            ID:          t.ID,
            KodeInvoice: t.KodeInvoice,
            HargaTotal:  t.HargaTotal,
            CreatedAt:   t.CreatedAt,
        })
    }
    return &model.TrxListResponse{Data: items}, nil
}

func (u *TrxUseCase) GetMyTrxById(userID, trxID uint) (*model.TrxResponse, error) {
    trx := new(entity.Trx)
    if err := u.TrxRepository.FindByIdAndUserId(trx, trxID, userID); err != nil {
        return nil, errors.New("no data trx")
    }
    var details []entity.DetailTrx
    if err := u.DetailTrxRepository.FindByTrxId(&details, trx.ID); err != nil {
        return nil, err
    }

    items := make([]model.TrxDetailItemResponse, 0, len(details))
    for _, d := range details {
        lp := new(entity.LogProduk)
        if err := u.LogProdukRepository.FindById(lp, d.IdLogProduk); err != nil {
            return nil, err
        }
        hargaSatuan, _ := strconv.Atoi(lp.HargaKonsumen)
        items = append(items, model.TrxDetailItemResponse{
            LogProdukID: lp.ID,
            NamaProduk:  lp.NamaProduk,
            Slug:        lp.Slug,
            Kuantitas:   d.Kuantitas,
            HargaSatuan: hargaSatuan,
            HargaTotal:  d.HargaTotal,
        })
    }

    return &model.TrxResponse{
        ID:          trx.ID,
        KodeInvoice: trx.KodeInvoice,
        HargaTotal:  trx.HargaTotal,
        MethodBayar: trx.MethodBayar,
        CreatedAt:   trx.CreatedAt,
        Items:       items,
    }, nil
}


