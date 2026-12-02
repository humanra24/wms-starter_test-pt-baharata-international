# WMS Starter

Starter untuk sesi live coding. Sistemnya miniatur warehouse management system (WMS):
gudang menyimpan barang di rak, pesanan marketplace masuk dari service lain, dan
warehouse-service membantu picker mengambil barang.

## Yang perlu dilakukan SEBELUM sesi

1. Pasang **Go 1.22+** dan **Node.js 20.9+**.
2. Jalankan:

   ```bash
   make install
   make run
   ```

3. Buka http://localhost:3000. Bila muncul **"Starter OK"**, kirim screenshot halaman itu ke pewawancara.
4. Siapkan tool AI yang biasa kamu pakai (Claude Code, Cursor, Copilot, ChatGPT, dll). Saat sesi
   kamu akan share seluruh layar, jadi pastikan tool itu terlihat di layar.

Soal live coding diberikan saat sesi, tidak sekarang. Kamu boleh membaca-baca starter ini sebelumnya.

### Tanpa make (mis. Windows)

Dua terminal:

```bash
# terminal 1
cd backend
go run ./cmd/server

# terminal 2
cd frontend
npm install
npm run dev
```

## Peta sistem

```
Browser ──► frontend (Next.js, :3000)
              │  fetch
              ▼
           warehouse-service (Go + Fiber, :8000)   ◄── kamu bekerja di sini
              │  HTTP
              ▼
           sumber pesanan (simulasi service lain, :8001)
```

## Struktur folder

````
## Struktur Folder

```text
wms-starter/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── data/
│   │   ├── bundle.json
│   │   ├── orders.json
│   │   └── produk.json
│   ├── internal/
│   │   ├── config/
│   │   │   └── config.go
│   │   ├── httpx/
│   │   │   └── respons.go
│   │   ├── master/
│   │   │   └── master.go
│   │   ├── produk/
│   │   │   ├── handler.go
│   │   │   ├── handler_test.go
│   │   │   └── service.go
│   │   ├── sumber/
│   │   │   └── server.go
│   │   └── warehouse/
│   │       ├── app.go
│   │       ├── ambil.go
│   │       ├── client.go
│   │       ├── picklist.go
│   │       └── picklist_service.go
│   ├── go.mod
│   └── go.sum
│
├── docs/
│   └── KONTRAK-SUMBER.md
│
├── frontend/
│   ├── app/
│   │   └── pick-list/
│   │       └── page.tsx
│   ├── lib/
│   │   ├── api.ts
│   │   └── types.ts
│   ├── components/
│   │   └── ui/
│   ├── package.json
│   └── ...
│
├── .gitignore
├── CATATAN.md
├── Makefile
└── README.md
````

### Keterangan Folder

- `backend/cmd/server`: Entry point untuk menjalankan Warehouse Service.
- `backend/internal/config`: Konfigurasi aplikasi dan environment.
- `backend/internal/httpx`: Helper response HTTP API.
- `backend/internal/master`: Membaca dan mengelola data master produk, bundle, dan gudang.
- `backend/internal/produk`: Handler dan service untuk pengelolaan produk.
- `backend/internal/sumber`: Simulasi Source Service beserta data pesanan.
- `backend/internal/warehouse`: Integrasi Source Service, pengambilan pesanan, dan perhitungan pick list.
- `backend/data`: Data JSON untuk produk, bundle, dan pesanan.
- `docs`: Dokumentasi kontrak API Source Service.
- `frontend/app`: Halaman aplikasi Next.js.
- `frontend/components`: Komponen UI yang digunakan frontend.
- `frontend/lib`: API client dan definisi tipe TypeScript.
- `CATATAN.md`: Catatan implementasi, asumsi, dan keputusan teknis.
- `Makefile`: Perintah bantu untuk instalasi, menjalankan, dan pengujian aplikasi.

````

## Endpoint yang sudah ada

- `GET http://localhost:8000/health`: warehouse hidup + apakah sumber terjangkau
- `GET http://localhost:8000/produk?gudang=Packing`: master produk (gudang: `Utama`, `Packing`, `Pangan`)
- Sumber pesanan di `:8001`: lihat `docs/KONTRAK-SUMBER.md`

## Perintah lain

```bash
make test        # go test ./... di backend
````
