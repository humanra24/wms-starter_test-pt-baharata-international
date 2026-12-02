"use client";

import { useEffect, useState } from "react";
import { apiGet, ApiError } from "@/lib/api";
import { DAFTAR_GUDANG, type Gudang, type PickListResponse } from "@/lib/types";

type FilterGudang = Gudang | "";

export default function PickListPage() {
  const [gudang, setGudang] = useState<FilterGudang>("");
  const [data, setData] = useState<PickListResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  useEffect(() => {
    let aktif = true;

    async function ambilPickList() {
      setLoading(true);
      setError("");
      setData(null);

      try {
        const query = gudang ? `?gudang=${encodeURIComponent(gudang)}` : "";

        const hasil = await apiGet<PickListResponse>(`/pick-list${query}`);

        if (aktif) {
          setData(hasil);
        }
      } catch (err) {
        if (aktif) {
          setError(
            err instanceof ApiError
              ? err.message
              : "Terjadi kesalahan saat mengambil pick list.",
          );
        }
      } finally {
        if (aktif) {
          setLoading(false);
        }
      }
    }

    ambilPickList();

    return () => {
      aktif = false;
    };
  }, [gudang, refreshKey]);

  const jumlahJenisBarang =
    data?.rak.reduce((total, rak) => total + rak.barang.length, 0) ?? 0;

  const jumlahUnit =
    data?.rak.reduce(
      (total, rak) =>
        total +
        rak.barang.reduce((subtotal, barang) => subtotal + barang.qty, 0),
      0,
    ) ?? 0;

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Pick List</h1>
          <p className="text-sm text-muted-foreground">
            Daftar barang yang perlu diambil berdasarkan lokasi rak.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setRefreshKey((value) => value + 1)}
          disabled={loading}
          className="rounded-md border px-4 py-2 text-sm font-medium transition hover:bg-accent disabled:cursor-not-allowed disabled:opacity-50"
        >
          {loading ? "Memuat..." : "Muat ulang"}
        </button>
      </div>

      <div className="rounded-lg border bg-card p-4">
        <label
          htmlFor="filter-gudang"
          className="mb-2 block text-sm font-medium"
        >
          Filter gudang
        </label>

        <select
          id="filter-gudang"
          value={gudang}
          onChange={(event) => setGudang(event.target.value as FilterGudang)}
          disabled={loading}
          className="w-full rounded-md border bg-background px-3 py-2 text-sm outline-none focus:ring-2 focus:ring-ring sm:max-w-xs"
        >
          <option value="">Semua Gudang</option>
          {DAFTAR_GUDANG.map((namaGudang) => (
            <option key={namaGudang} value={namaGudang}>
              {namaGudang}
            </option>
          ))}
        </select>
      </div>

      {loading && (
        <div
          role="status"
          className="rounded-lg border p-8 text-center text-sm text-muted-foreground"
        >
          Mengambil data pick list...
        </div>
      )}

      {!loading && error && (
        <div
          role="alert"
          className="rounded-lg border border-red-300 bg-red-50 p-5 text-red-800 dark:border-red-900 dark:bg-red-950 dark:text-red-200"
        >
          <h2 className="font-semibold">Gagal mengambil pick list</h2>
          <p className="mt-1 text-sm">{error}</p>
          <button
            type="button"
            onClick={() => setRefreshKey((value) => value + 1)}
            className="mt-3 rounded-md border border-current px-3 py-1.5 text-sm font-medium hover:bg-black/5"
          >
            Coba lagi
          </button>
        </div>
      )}

      {!loading && !error && data && (
        <>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <SummaryCard label="Pesanan" value={data.jumlah_pesanan} />
            <SummaryCard label="Jumlah Rak" value={data.rak.length} />
            <SummaryCard label="Jenis Barang" value={jumlahJenisBarang} />
            <SummaryCard label="Total Unit" value={jumlahUnit} />
          </div>

          {data.tak_terpetakan.length > 0 && (
            <section
              aria-labelledby="unmapped-title"
              className="rounded-lg border border-amber-400 bg-amber-50 p-4 dark:border-amber-700 dark:bg-amber-950/40"
            >
              <div className="flex flex-col gap-1">
                <h2
                  id="unmapped-title"
                  className="font-semibold text-amber-900 dark:text-amber-200"
                >
                  ⚠ Barang belum terpetakan ({data.tak_terpetakan.length})
                </h2>
                <p className="text-sm text-amber-800 dark:text-amber-300">
                  Barang berikut belum dapat ditentukan lokasi raknya. Periksa
                  SKU dan master produk sebelum proses picking.
                </p>
              </div>

              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[500px] text-left text-sm">
                  <thead>
                    <tr className="border-b border-amber-300 text-amber-900 dark:border-amber-800 dark:text-amber-200">
                      <th className="px-3 py-2">No. Pesanan</th>
                      <th className="px-3 py-2">SKU</th>
                      <th className="px-3 py-2">Nama Barang</th>
                      <th className="px-3 py-2 text-right">Qty</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.tak_terpetakan.map((item, index) => (
                      <tr
                        key={`${item.order_id}-${item.sku}-${index}`}
                        className="border-b border-amber-200 last:border-0 dark:border-amber-900"
                      >
                        <td className="px-3 py-2 font-medium">
                          {item.order_id}
                        </td>
                        <td className="px-3 py-2">
                          {item.sku || (
                            <span className="italic text-amber-700 dark:text-amber-300">
                              SKU kosong
                            </span>
                          )}
                        </td>
                        <td className="px-3 py-2">{item.product_name}</td>
                        <td className="px-3 py-2 text-right font-semibold">
                          {item.qty}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}

          {data.rak.length === 0 && data.tak_terpetakan.length === 0 && (
            <div className="rounded-lg border p-10 text-center">
              <h2 className="font-semibold">Tidak ada barang untuk diambil</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Belum ada pesanan berstatus APPROVED pada filter gudang ini.
              </p>
            </div>
          )}

          {data.rak.length > 0 && (
            <section className="space-y-4">
              <div>
                <h2 className="text-lg font-semibold">Daftar Barang per Rak</h2>
                <p className="text-sm text-muted-foreground">
                  {data.gudang || "Semua Gudang"} · Urut berdasarkan kode rak
                  dan SKU
                </p>
              </div>

              <div className="grid gap-4 lg:grid-cols-2">
                {data.rak.map((rak) => (
                  <div
                    key={rak.rak}
                    className="overflow-hidden rounded-lg border bg-card"
                  >
                    <div className="flex items-center justify-between border-b bg-muted/50 px-4 py-3">
                      <h3 className="font-semibold">Rak {rak.rak}</h3>
                      <span className="text-xs text-muted-foreground">
                        {rak.barang.length} jenis barang
                      </span>
                    </div>

                    <div className="divide-y">
                      {rak.barang.map((barang) => (
                        <div
                          key={barang.sku}
                          className="flex items-center justify-between gap-4 px-4 py-3"
                        >
                          <div className="min-w-0">
                            <p className="font-medium">{barang.nama}</p>
                            <p className="text-xs text-muted-foreground">
                              SKU: {barang.sku}
                            </p>
                          </div>
                          <div className="shrink-0 text-right">
                            <p className="text-xl font-bold tabular-nums">
                              {barang.qty}
                            </p>
                            <p className="text-xs text-muted-foreground">
                              unit
                            </p>
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}
        </>
      )}
    </div>
  );
}

function SummaryCard({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-lg border bg-card p-4">
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="mt-1 text-2xl font-semibold tabular-nums">
        {value.toLocaleString("id-ID")}
      </p>
    </div>
  );
}
