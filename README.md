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

```
## Struktur Folder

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
```

### Keterangan Folder

- `backend/cmd/server`: Entry point untuk inisialisasi dan menjalankan Warehouse Service.
- `backend/internal/config`: Membaca dan mengelola konfigurasi aplikasi dari environment.
- `backend/internal/httpx`: Menyediakan helper untuk standarisasi response HTTP API.
- `backend/internal/master`: Memuat dan menyediakan akses data master produk, bundle, serta informasi gudang dan rak.
- `backend/internal/produk`: Menangani endpoint dan business logic pengelolaan produk, termasuk pengujian service.
- `backend/internal/sumber`: Menyediakan Source Service simulasi sebagai sumber data pesanan.
- `backend/internal/warehouse`: Menangani proses warehouse, meliputi:
  - `app.go`: Inisialisasi aplikasi Fiber dan registrasi route.
  - `client.go`: Komunikasi HTTP dengan Source Service untuk mengambil pesanan dan memperbarui status pesanan.
  - `picklist.go`: Handler endpoint pengambilan pick list.
  - `picklist_service.go`: Business logic agregasi pesanan, ekspansi bundle, pengelompokan produk berdasarkan rak, dan penanganan produk yang belum terpetakan.
  - `ambil.go`: Handler proses pengambilan pesanan dan perubahan status menjadi `PICKING`.
- `backend/data`: Menyimpan data JSON untuk master produk, bundle, dan pesanan.
- `docs`: Dokumentasi kontrak komunikasi API antara Warehouse Service dan Source Service.
- `frontend/app`: Halaman dan routing aplikasi Next.js, termasuk halaman Pick List.
- `frontend/components`: Komponen antarmuka yang digunakan kembali pada halaman frontend.
- `frontend/lib`: Modul pendukung frontend, termasuk API client (`api.ts`) dan definisi tipe data TypeScript (`types.ts`).
- `CATATAN.md`: Dokumentasi catatan implementasi, asumsi, batasan, dan keputusan teknis selama pengerjaan.
- `Makefile`: Menyediakan perintah otomatis untuk instalasi dependency, menjalankan aplikasi, dan menjalankan pengujian.

````

## Endpoint yang sudah ada

- `GET http://localhost:8000/health`: warehouse hidup + apakah sumber terjangkau
- `GET http://localhost:8000/produk?gudang=Packing`: master produk (gudang: `Utama`, `Packing`, `Pangan`)
- Sumber pesanan di `:8001`: lihat `docs/KONTRAK-SUMBER.md`

## Perintah lain

```bash
make test        # go test ./... di backend
````
