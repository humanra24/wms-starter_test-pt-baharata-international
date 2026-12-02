package warehouse

import (
	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
)

func pickListHandler(service *PickListService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		gudang := c.Query("gudang")

		if gudang != "" && !master.GudangDikenal(gudang) {
			return httpx.Gagal(
				c,
				fiber.StatusBadRequest,
				"gudang tidak dikenal: "+gudang,
			)
		}

		hasil, err := service.Daftar(gudang)
		if err != nil {
			return httpx.Gagal(
				c,
				fiber.StatusBadGateway,
				"gagal mengambil pick list: "+err.Error(),
			)
		}

		return httpx.OK(c, hasil)
	}
}
