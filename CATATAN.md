# Catatan Implementasi WMS

## 1. Gambaran Umum

Aplikasi WMS dibuat menggunakan:

- Backend: Go dan Fiber v2.
- Frontend: Next.js App Router dan TypeScript.
- Data master produk dan bundle: JSON.
- Data pesanan: diperoleh melalui HTTP dari source service.
- Penyimpanan warehouse: in-memory, tanpa database.

## 2. Asumsi dan Aturan Bisnis

1. Setiap produk fisik memiliki satu gudang dan satu rak tetap.
2. Pesanan yang masuk ke pick list hanya pesanan berstatus APPROVED.
3. Pesanan berstatus PICKING tidak boleh muncul dalam pick list.
4. Bundle dipecah menjadi komponen produk fisik berdasarkan master bundle.
5. Kuantitas produk dijumlahkan dari seluruh pesanan APPROVED.
6. Filter gudang diterapkan setelah bundle dipecah menjadi produk fisik.
7. Barang yang tidak memiliki SKU atau tidak ditemukan di master produk dimasukkan ke `tak_terpetakan`.
8. Barang tidak terpetakan tetap ditampilkan meskipun filter gudang digunakan.
9. `jumlah_pesanan` menghitung seluruh pesanan APPROVED yang dipertimbangkan, bukan hanya pesanan yang memiliki barang di gudang terpilih.
10. Urutan rak dan SKU menggunakan urutan alfabetis menaik.

## 3. Integrasi Source Service

Warehouse mengambil pesanan melalui HTTP:

- `GET /orders`
- `GET /orders/:order_id`
- `GET /health`

Pengambilan daftar pesanan menggunakan pagination dengan ukuran halaman maksimal 100.

Warehouse tidak membaca `orders.json` secara langsung dan tidak mengubah implementasi source service.

## 4. Penanganan Error

- Gudang tidak dikenal: HTTP 400.
- Source service tidak dapat dihubungi atau mengembalikan error: HTTP 502.
- Kondisi tidak ada barang: response sukses dengan array kosong.
- Frontend membedakan loading, error, dan kondisi kosong.

## 5. Batasan Saat Ini

- Belum menggunakan database.
- Data master produk dan bundle masih menggunakan file JSON.
- Data pesanan diperoleh melalui HTTP dari Source Service.
- Belum tersedia autentikasi dan otorisasi.
- Status pesanan dikelola oleh Source Service, bukan disimpan secara lokal oleh Warehouse.

## 6. Fitur Stretch: Ambil Pesanan

Fitur pengambilan pesanan diimplementasikan melalui endpoint:

`POST /pesanan/:id/ambil`

Alur implementasi:

1. Warehouse menerima permintaan pengambilan pesanan.
2. Warehouse meneruskan perubahan status ke Source Service melalui HTTP `PATCH /orders/:order_id/status`.
3. Source Service memvalidasi bahwa pesanan masih berstatus `APPROVED`.
4. Jika validasi berhasil, Source Service mengubah status menjadi `PICKING`.
5. Jika pesanan sudah tidak berstatus `APPROVED`, Source Service mengembalikan HTTP 409.
6. Pesanan berstatus `PICKING` otomatis tidak muncul lagi pada Pick List karena daftar pesanan hanya mengambil status `APPROVED`.

Validasi perubahan status dan pencegahan pemrosesan ganda menjadi tanggung jawab Source Service agar perubahan status dilakukan secara atomik.

Warehouse tidak membaca atau mengubah `orders.json` secara langsung dan tidak mengubah implementasi Source Service.

### Batasan dan Asumsi

- Keberhasilan fitur ini bergantung pada ketersediaan endpoint PATCH di Source Service.
- Jika Source Service tidak dapat dihubungi atau mengembalikan error internal, Warehouse mengembalikan HTTP 502.
- Warehouse tidak menyimpan salinan status pesanan secara lokal.
- Belum tersedia fitur pembatalan pengambilan pesanan dari status `PICKING`.
