/** The words of the shell and the signed-in pages: the copy table of `docs/modules/auth/ui.md`. */
export const SHELL_TEXT = {
    home: "Beranda",
    group: "Grup",
    company: "Perusahaan",
    searchCompany: "Cari perusahaan",
    pickCompany: "Pilih Perusahaan",
    noCompany: "Perusahaan tidak ditemukan",
    openMenu: "Buka menu",
    menu: "Menu",
    collapseMenu: "Ciutkan menu",
    expandMenu: "Lebarkan menu",
    recoveryCodes: "Kode Cadangan",
    signOut: "Keluar",
    openEmployeeApp: "Buka Aplikasi Karyawan",
    /** The labels of the menu groups (`docs/modules/organization/ui.md`). CSS makes them uppercase. */
    menuGroups: { main: "Utama", organization: "Organisasi", access: "Akses" },
} as const;

export const START_TEXT = {
    /** The copy table of `docs/modules/company/ui.md` → Start. */
    groupTitle: "Beranda Grup",
    groupHint: "Siapkan Grup dan setiap Perusahaan di sini.",
    emptyCompany: "Belum ada menu untuk perusahaan ini",
    emptyGroup: "Belum ada menu untuk Grup",
    emptyHint: "Menu akan tampil di sini setelah tersedia untuk akun Anda.",
    noAccessTitle: "Akun Anda belum memiliki akses ke Aplikasi HR",
    noAccessHint: "Hubungi HR perusahaan Anda jika membutuhkannya.",
} as const;

export const WARNING_TEXT = {
    title: (minutes: number) => `Anda akan keluar dalam ${minutes} menit`,
    idle: "Pilih Tetap Masuk agar isian Anda tidak hilang.",
    fixed: "Batas waktu masuk 12 jam hampir habis. Simpan pekerjaan Anda, lalu masuk lagi.",
    stay: "Tetap Masuk",
    close: "Tutup",
} as const;
