import type { components } from "@hris/api-client";
import type { FeatureErrors } from "@hris/web-core/messages";

type Schemas = components["schemas"];
type Location = Schemas["LocationDTO"];

/** A new value of an enum fails the type check here (FU07). */
export const LOCATION_KIND = {
    office: "Kantor",
    store: "Outlet",
    warehouse: "Gudang",
    factory: "Pabrik",
    other: "Lainnya",
} satisfies Record<Location["kind"], string>;
export const TIME_ZONE = {
    "Asia/Jakarta": "WIB",
    "Asia/Makassar": "WITA",
    "Asia/Jayapura": "WIT",
} satisfies Record<Location["time_zone"], string>;
export const LOCATION_STATUS = { active: "Aktif", inactive: "Nonaktif" } satisfies Record<Location["status"], string>;
export const STATUS_TONE = { active: "success", inactive: "neutral" } as const satisfies Record<
    Location["status"],
    string
>;

/** The short name of a region, as the box "Wilayah" shows it. */
export function regionName({
    village_name,
    district_name,
}: Pick<Schemas["RegionDTO"], "village_name" | "district_name">) {
    return village_name ? `${village_name}, ${district_name}` : `Kecamatan ${district_name}`;
}

/** One result of the search of a region. A district has no village and no postal code. */
export function regionLabel({
    village_name,
    district_name,
    regency_name,
    province_name,
    postal_code,
}: Pick<Schemas["RegionDTO"], "village_name" | "district_name" | "regency_name" | "province_name" | "postal_code">) {
    const levels = `${regionName({ village_name, district_name })}, ${regency_name}, ${province_name}`;
    return postal_code ? `${levels} ${postal_code}` : levels;
}

export const LOCATION_ERRORS = {
    "code.taken": "Kode ini sudah dipakai.",
    "name.taken": "Nama ini sudah dipakai.",
    in_use: "Lokasi ini sudah dipakai, jadi tidak dapat dihapus. Nonaktifkan saja.",
    limit_reached: "Jumlah Lokasi sudah mencapai batas 500.",
} satisfies FeatureErrors;

/** The search of an address: 429, 503, and 504. */
export const PLACE_ERRORS = {
    rate_limited: "Pencarian sedang ramai. Coba lagi sebentar.",
    unavailable: "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat.",
    timeout: "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat.",
} satisfies FeatureErrors;

/** The copy table of `docs/modules/location/ui.md`, word by word (DS-W10). The messages of the fields are in the schema. */
export const LOCATION_TEXT = {
    title: "Lokasi",
    hintGroup: "Tempat kerja karyawan di setiap Perusahaan.",
    hintCompany: "Tempat kerja karyawan di Perusahaan ini.",
    chooseCompany: "Pilih Perusahaan",
    chooseCompanyHint: "Lokasi dikelola untuk satu Perusahaan setiap kali.",
    empty: "Belum ada Lokasi",
    emptyHint: "Tambahkan tempat kerja pertama Perusahaan ini.",
    noMatch: "Lokasi tidak ditemukan",
    noMatchHint: "Ubah pencarian atau filter.",
    companyFilter: "Perusahaan",
    search: "Cari",
    searchHint: "Cari nama atau kode",
    kind: "Jenis",
    allKinds: "Semua Jenis",
    status: "Status",
    allStatuses: "Semua Status",
    resetFilters: "Hapus Filter",
    add: "Tambah Lokasi",
    codeHelp: "Singkatan yang unik di Perusahaan ini, paling banyak 20 karakter. Contoh: JKT-01.",
    identityCard: "Identitas",
    addressCard: "Alamat dan Wilayah",
    pointCard: "Titik di Peta (opsional)",
    contactCard: "Kontak",
    pointHelp: "Klik peta, geser pin, atau isi koordinat.",
    radiusHelp: "50 sampai 1.000 meter.",
    zoneHelp: "Terisi dari provinsi. Ubah hanya jika salah.",
    zoneDiffers: (zone: string) => `Zona waktu provinsi ini adalah ${zone}.`,
    phoneHelp: "Nomor tempat kerja, bukan nomor pribadi.",
    addressHelp: "Jalan, nomor, dan patokan.",
    regionPlaceholder: "Cari kelurahan, kecamatan, atau kode pos",
    village: "Kelurahan/Desa",
    district: "Kecamatan",
    regency: "Kabupaten/Kota",
    province: "Provinsi",
    searching: "Mencari...",
    noRegion: "Wilayah tidak ditemukan. Coba nama kecamatan atau kode pos.",
    moreRegions: "Hanya 20 hasil pertama. Tambahkan nama kota.",
    regionFailed: "Wilayah tidak dapat dimuat.",
    postalCodeHelp: "Terisi dari kelurahan. Ubah jika salah.",
    loaded: (count: string) => `${count} Lokasi dimuat`,
    loadingMore: "Memuat...",
    loadMore: "Muat Lagi",
    moreFailed: "Lokasi berikutnya tidak dapat dimuat.",
    placeBox: "Cari di Peta",
    placeBoxHint: "Cari tempat atau alamat",
    currentPosition: "Lokasi Saat Ini",
    locating: "Mencari lokasi...",
    positionFound: (meters: string) =>
        `Titik diambil dari perangkat ini, akurasi sekitar ${meters} meter. Geser pin jika kurang tepat.`,
    positionRough: (meters: string) => `Akurasi hanya sekitar ${meters} meter. Geser pin ke posisi yang benar.`,
    positionRefused: "Browser tidak memberi izin lokasi. Buka izin lokasi di browser, atau cari tempatnya di peta.",
    positionMissing: "Lokasi perangkat tidak terdeteksi. Coba lagi, atau cari tempatnya di peta.",
    positionAbroad: "Lokasi perangkat ini di luar Indonesia. Cari tempatnya di peta.",
    suggestedAddress: (address: string) => `Alamat di titik ini: ${address}.`,
    useAddress: "Pakai Alamat Ini",
    noSuggestedRegion: "Wilayah tidak dikenali. Pilih sendiri di kotak Wilayah.",
    noSuggestion: "Alamat di titik ini tidak ditemukan. Isi sendiri.",
    noPlace: "Alamat tidak ditemukan. Coba alamat yang lebih singkat, atau klik peta.",
    mapFailed: "Peta tidak dapat dimuat. Koordinat tetap dapat diisi.",
    deactivate: (name: string) => `Nonaktifkan ${name}?`,
    deactivateEffect: "Lokasi ini tidak dapat dipilih lagi. Datanya tetap tersimpan.",
    remove: (name: string) => `Hapus ${name}?`,
    removeEffect: "Lokasi ini dihapus permanen.",
    saved: "Lokasi disimpan",
    deactivated: "Lokasi dinonaktifkan",
    activated: "Lokasi diaktifkan",
    removed: "Lokasi dihapus",
    /** Tambah has no `Idempotency-Key`, so the person looks at the list first (DS-M07, S11). */
    uncertain: "Status penyimpanan belum pasti. Periksa daftar Lokasi dahulu.",
} as const;
