package warehouse

import (
	"fmt"
	"sort"

	"wms-starter/internal/master"
)

type PickListService struct {
	repo        *master.Repository
	sumber      *SumberClient
	statusStore *OrderStatusStore
}

func NewPickListService(
	repo *master.Repository,
	sumber *SumberClient,
	statusStore *OrderStatusStore,
) *PickListService {
	return &PickListService{
		repo:        repo,
		sumber:      sumber,
		statusStore: statusStore,
	}
}

type PickList struct {
	Gudang        string          `json:"gudang"`
	JumlahPesanan int             `json:"jumlah_pesanan"`
	Rak           []RakGroup      `json:"rak"`
	TakTerpetakan []BarangUnknown `json:"tak_terpetakan"`
}

type RakGroup struct {
	Rak    string       `json:"rak"`
	Barang []BarangPick `json:"barang"`
}

type BarangPick struct {
	SKU  string `json:"sku"`
	Nama string `json:"nama"`
	Qty  int    `json:"qty"`
}

type BarangUnknown struct {
	OrderID     string `json:"order_id"`
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
}

func (s *PickListService) Daftar(gudang string) (*PickList, error) {
	if gudang != "" && !master.GudangDikenal(gudang) {
		return nil, fmt.Errorf("gudang tidak dikenal: %s", gudang)
	}

	orders, err := s.sumber.DaftarApproved()
	if err != nil {
		return nil, err
	}

	// Hilangkan pesanan yang sudah diambil oleh petugas Warehouse.
	pesananSiapDiambil := make([]Order, 0, len(orders))

	for _, order := range orders {
		if s.statusStore.SudahPicking(order.OrderID) {
			continue
		}

		pesananSiapDiambil = append(pesananSiapDiambil, order)
	}

	orders = pesananSiapDiambil

	hasil := &PickList{
		Gudang:        gudang,
		JumlahPesanan: len(orders),
		Rak:           []RakGroup{},
		TakTerpetakan: []BarangUnknown{},
	}

	// rak -> SKU -> barang
	agregasi := make(map[string]map[string]*BarangPick)

	tambahProduk := func(p master.Produk, qty int) {
		// Filter gudang dilakukan setelah bundle dipecah.
		if gudang != "" && p.Gudang != gudang {
			return
		}

		if agregasi[p.Rak] == nil {
			agregasi[p.Rak] = make(map[string]*BarangPick)
		}

		if barang, ada := agregasi[p.Rak][p.SKU]; ada {
			barang.Qty += qty
			return
		}

		agregasi[p.Rak][p.SKU] = &BarangPick{
			SKU:  p.SKU,
			Nama: p.Nama,
			Qty:  qty,
		}
	}

	for _, order := range orders {
		for _, item := range order.Items {
			// Prioritaskan SKU produk fisik.
			if produk, ada := s.repo.CariProduk(item.SKU); ada {
				tambahProduk(produk, item.Qty)
				continue
			}

			// Jika bukan produk fisik, periksa bundle.
			if bundle, ada := s.repo.CariBundle(item.SKU); ada {
				for _, isi := range bundle.Isi {
					produk, ditemukan := s.repo.CariProduk(isi.SKU)

					if !ditemukan {
						hasil.TakTerpetakan = append(
							hasil.TakTerpetakan,
							BarangUnknown{
								OrderID:     order.OrderID,
								SKU:         isi.SKU,
								ProductName: isi.SKU,
								Qty:         item.Qty * isi.Qty,
							},
						)
						continue
					}

					tambahProduk(produk, item.Qty*isi.Qty)
				}
				continue
			}

			// SKU tidak dikenal, jangan menebak lokasi.
			hasil.TakTerpetakan = append(
				hasil.TakTerpetakan,
				BarangUnknown{
					OrderID:     order.OrderID,
					SKU:         item.SKU,
					ProductName: item.ProductName,
					Qty:         item.Qty,
				},
			)
		}
	}

	// Urutkan kode rak.
	rakList := make([]string, 0, len(agregasi))
	for rak := range agregasi {
		rakList = append(rakList, rak)
	}
	sort.Strings(rakList)

	for _, rak := range rakList {
		barangMap := agregasi[rak]

		skuList := make([]string, 0, len(barangMap))
		for sku := range barangMap {
			skuList = append(skuList, sku)
		}
		sort.Strings(skuList)

		group := RakGroup{
			Rak:    rak,
			Barang: []BarangPick{},
		}

		for _, sku := range skuList {
			group.Barang = append(group.Barang, *barangMap[sku])
		}

		hasil.Rak = append(hasil.Rak, group)
	}

	return hasil, nil
}
