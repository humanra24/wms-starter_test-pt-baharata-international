export type Gudang = "Utama" | "Packing" | "Pangan";

export const DAFTAR_GUDANG: Gudang[] = ["Utama", "Packing", "Pangan"];

export type Produk = {
  sku: string;
  nama: string;
  gudang: Gudang;
  rak: string;
};

export type BarangPick = {
  sku: string;
  nama: string;
  qty: number;
};

export type RakGroup = {
  rak: string;
  barang: BarangPick[];
};

export type BarangTidakTerpetakan = {
  order_id: string;
  sku: string;
  product_name: string;
  qty: number;
};

export type PickListResponse = {
  gudang: string;
  jumlah_pesanan: number;
  rak: RakGroup[];
  tak_terpetakan: BarangTidakTerpetakan[];
};
