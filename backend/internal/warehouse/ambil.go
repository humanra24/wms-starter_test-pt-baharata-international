package warehouse

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
)

type ambilPesananResponse struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

func ambilPesananHandler(
	sumber *SumberClient,
	statusStore *OrderStatusStore,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		orderID := strings.TrimSpace(c.Params("id"))

		if orderID == "" {
			return httpx.Gagal(c, 400, "ID pesanan wajib diisi")
		}

		// Verifikasi keberadaan dan status pesanan melalui Source Service.
		order, err := sumber.DetailPesanan(orderID)
		if err != nil {
			var apiError *SumberAPIError

			if errors.As(err, &apiError) {
				if apiError.StatusCode == 404 {
					return httpx.Gagal(c, 404, "pesanan tidak ditemukan")
				}
			}

			return httpx.Gagal(
				c,
				502,
				"gagal mengambil detail dari source service",
			)
		}

		if order.Status != "APPROVED" {
			return httpx.Gagal(
				c,
				409,
				"pesanan tidak berstatus APPROVED",
			)
		}

		// Operasi atomik: hanya satu request yang boleh berhasil.
		if !statusStore.TandaiPicking(orderID) {
			return httpx.Gagal(
				c,
				409,
				"pesanan sudah diambil sebelumnya",
			)
		}

		return httpx.OK(c, ambilPesananResponse{
			OrderID: orderID,
			Status:  "PICKING",
		})
	}
}
