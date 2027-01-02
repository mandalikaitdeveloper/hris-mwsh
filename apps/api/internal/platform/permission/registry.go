package permission

// The keys of the module company (docs/modules/company/README.md).
const (
	CompanyRead              Key = "company:read"
	CompanyWrite             Key = "company:write"
	CompanySetupRead         Key = "company_setup:read"
	CompanySetupWrite        Key = "company_setup:write"
	CompanySetupChangeStatus Key = "company_setup:change_status"
	CompanySetupExport       Key = "company_setup:export"
)

// The keys of the module location (docs/modules/location/README.md).
const (
	LocationRead        Key = "location:read"
	LocationWrite       Key = "location:write"
	LocationDelete      Key = "location:delete"
	LocationImport      Key = "location:import"
	LocationSetupRead   Key = "location_setup:read"
	LocationSetupWrite  Key = "location_setup:write"
	LocationSetupDelete Key = "location_setup:delete"
	LocationSetupImport Key = "location_setup:import"
)

// The keys of the module organization (docs/modules/organization/README.md).
const (
	OrganizationRead        Key = "organization:read"
	OrganizationWrite       Key = "organization:write"
	OrganizationDelete      Key = "organization:delete"
	OrganizationGrant       Key = "organization:grant"
	OrganizationSetupRead   Key = "organization_setup:read"
	OrganizationSetupWrite  Key = "organization_setup:write"
	OrganizationSetupDelete Key = "organization_setup:delete"
	OrganizationSetupGrant  Key = "organization_setup:grant"
	GroupRoleRead           Key = "group_role:read"
	GroupRoleWrite          Key = "group_role:write"
	GroupRoleDelete         Key = "group_role:delete"
	GroupRoleGrant          Key = "group_role:grant"
)

// The keys of the module auth (docs/modules/organization/README.md, docs/modules/auth/README.md).
const (
	AccountRead             Key = "account:read"
	AccountWrite            Key = "account:write"
	AccountAccess           Key = "account:access"
	AccountExport           Key = "account:export"
	AccountSetupRead        Key = "account_setup:read"
	AccountSetupWrite       Key = "account_setup:write"
	AccountSetupAccess      Key = "account_setup:access"
	AccountSetupResetFactor Key = "account_setup:reset_factor"
	AccountSetupExport      Key = "account_setup:export"
)

// The choices that a form of another module needs (docs/modules/organization/api.md → Options endpoints).
const (
	RefCompany     Reference = "company"
	RefCompanyRole Reference = "company_role"
	RefGroupRole   Reference = "group_role"
)

// owners maps a reference to the read keys of the module that owns the data, one per scope.
var owners = map[Reference][]Key{
	RefCompany:     {CompanySetupRead},
	RefCompanyRole: {OrganizationRead, OrganizationSetupRead},
	RefGroupRole:   {GroupRoleRead},
}

// The names of the modules in the editor. They equal the entries of the sidebar.
const (
	moduleProfile      = "Profil Perusahaan"
	moduleCompanies    = "Perusahaan"
	moduleOrganization = "Struktur Organisasi"
	moduleLocation     = "Lokasi"
	modulePeople       = "Pengguna"
	moduleGroupRoles   = "Role Grup"

	labelRead   = "Lihat"
	labelWrite  = "Kelola"
	labelDelete = "Hapus permanen"
	labelGrant  = "Atur hak akses"
	labelAccess = "Tautan akses"
	labelExport = "Unduh dan cetak"
	labelImport = "Impor"

	helpAccess       = "Membuat tautan akses dan mengakhiri semua akses orang lain."
	helpExport       = "Mengunduh daftar sebagai CSV dan mencetaknya."
	helpExportPeople = helpExport + " Berkas berisi data orang."
)

// entries is the registry in the order of the editor: by module as in the sidebar, the read key first.
var entries = []Entry{
	{CompanyRead, Def{Scope: Company, Module: moduleProfile, Level: LevelRead, Label: labelRead}},
	{CompanyWrite, Def{
		Scope: Company, Module: moduleProfile, Level: LevelWrite, Label: labelWrite, Requires: []Key{CompanyRead},
		Help: "Mengubah nama, alamat, kontak, dan logo Perusahaan.",
	}},
	{OrganizationRead, Def{Scope: Company, Module: moduleOrganization, Level: LevelRead, Label: labelRead}},
	{OrganizationWrite, Def{
		Scope: Company, Module: moduleOrganization, Level: LevelWrite, Label: labelWrite, Requires: []Key{OrganizationRead},
		Help: "Menambah dan mengubah Divisi dan Jabatan.",
	}},
	{OrganizationDelete, Def{
		Scope: Company, Module: moduleOrganization, Level: LevelAction, Label: labelDelete, Requires: []Key{OrganizationRead},
		Help: "Menghapus Divisi dan Jabatan yang tidak dipakai.",
	}},
	{OrganizationGrant, Def{
		Scope: Company, Module: moduleOrganization, Level: LevelAction, Label: labelGrant, Requires: []Key{OrganizationRead},
		Help: "Hanya dapat memberi dan mencabut hak akses yang juga dimiliki sendiri.",
	}},
	{LocationRead, Def{Scope: Company, Module: moduleLocation, Level: LevelRead, Label: labelRead}},
	{LocationWrite, Def{
		Scope: Company, Module: moduleLocation, Level: LevelWrite, Label: labelWrite, Requires: []Key{LocationRead},
		Help: "Menambah, mengubah, menonaktifkan, dan mengaktifkan Lokasi.",
	}},
	{LocationDelete, Def{
		Scope: Company, Module: moduleLocation, Level: LevelAction, Label: labelDelete, Requires: []Key{LocationRead},
		Help: "Menghapus Lokasi yang tidak dipakai.",
	}},
	{LocationImport, Def{
		Scope: Company, Module: moduleLocation, Level: LevelAction, Label: labelImport, Requires: []Key{LocationRead},
		Help: "Menambah dan mengubah banyak Lokasi dari satu berkas CSV.",
	}},
	{AccountRead, Def{
		Scope: Company, Module: modulePeople, Level: LevelRead, Label: labelRead, References: []Reference{RefCompanyRole},
	}},
	{AccountWrite, Def{
		Scope: Company, Module: modulePeople, Level: LevelWrite, Label: labelWrite, Requires: []Key{AccountRead},
		References: []Reference{RefCompanyRole},
		// The exception to S27: this key alone does not give every Jabatan (organization BR9).
		Help: "Hanya dapat memberi Jabatan yang semua hak aksesnya juga dimiliki sendiri.",
	}},
	{AccountAccess, Def{
		Scope: Company, Module: modulePeople, Level: LevelAction, Label: labelAccess, Requires: []Key{AccountRead},
		Help: helpAccess,
	}},
	{AccountExport, Def{
		Scope: Company, Module: modulePeople, Level: LevelAction, Label: labelExport, Requires: []Key{AccountRead},
		Help: helpExportPeople,
	}},

	{CompanySetupRead, Def{Scope: Group, Module: moduleCompanies, Level: LevelRead, Label: labelRead}},
	{CompanySetupWrite, Def{
		Scope: Group, Module: moduleCompanies, Level: LevelWrite, Label: labelWrite, Requires: []Key{CompanySetupRead},
		Help: "Menambah dan mengubah Perusahaan, logonya, dan nama Grup.",
	}},
	{CompanySetupChangeStatus, Def{
		Scope: Group, Module: moduleCompanies, Level: LevelAction, Label: "Nonaktifkan dan aktifkan",
		Requires: []Key{CompanySetupRead},
		Help:     "Menonaktifkan Perusahaan menutup aplikasi untuk semua orang di Perusahaan itu.",
	}},
	{CompanySetupExport, Def{
		Scope: Group, Module: moduleCompanies, Level: LevelAction, Label: labelExport, Requires: []Key{CompanySetupRead},
		Help: helpExport,
	}},
	{OrganizationSetupRead, Def{
		Scope: Group, Module: moduleOrganization, Level: LevelRead, Label: labelRead, References: []Reference{RefCompany},
	}},
	{OrganizationSetupWrite, Def{
		Scope: Group, Module: moduleOrganization, Level: LevelWrite, Label: labelWrite, Requires: []Key{OrganizationSetupRead},
		References: []Reference{RefCompany},
		Help:       "Menambah, mengubah, dan menyalin Divisi dan Jabatan setiap Perusahaan, serta mengatur Posisi.",
	}},
	{OrganizationSetupDelete, Def{
		Scope: Group, Module: moduleOrganization, Level: LevelAction, Label: labelDelete, Requires: []Key{OrganizationSetupRead},
		Help: "Menghapus Divisi, Jabatan, dan Posisi yang tidak dipakai.",
	}},
	{OrganizationSetupGrant, Def{
		Scope: Group, Module: moduleOrganization, Level: LevelAction, Label: "Atur hak akses Perusahaan",
		Requires: []Key{OrganizationSetupRead},
		Help:     "Memberi dan mencabut setiap hak akses Jabatan di semua Perusahaan, juga yang tidak dimiliki sendiri.",
	}},
	{LocationSetupRead, Def{
		Scope: Group, Module: moduleLocation, Level: LevelRead, Label: labelRead, References: []Reference{RefCompany},
	}},
	{LocationSetupWrite, Def{
		Scope: Group, Module: moduleLocation, Level: LevelWrite, Label: labelWrite, Requires: []Key{LocationSetupRead},
		References: []Reference{RefCompany},
		Help:       "Menambah, mengubah, menonaktifkan, dan mengaktifkan Lokasi setiap Perusahaan.",
	}},
	{LocationSetupDelete, Def{
		Scope: Group, Module: moduleLocation, Level: LevelAction, Label: labelDelete, Requires: []Key{LocationSetupRead},
		Help: "Menghapus Lokasi yang tidak dipakai.",
	}},
	{LocationSetupImport, Def{
		Scope: Group, Module: moduleLocation, Level: LevelAction, Label: labelImport, Requires: []Key{LocationSetupRead},
		Help: "Menambah dan mengubah Lokasi banyak Perusahaan dari satu berkas CSV.",
	}},
	{AccountSetupRead, Def{
		Scope: Group, Module: modulePeople, Level: LevelRead, Label: labelRead, References: []Reference{RefCompany, RefCompanyRole},
	}},
	{AccountSetupWrite, Def{
		Scope: Group, Module: modulePeople, Level: LevelWrite, Label: labelWrite, Requires: []Key{AccountSetupRead},
		References: []Reference{RefCompany, RefCompanyRole, RefGroupRole},
		// The exception to S27 again (organization BR18).
		Help: "Memberi Jabatan yang memiliki hak akses juga membutuhkan hak “Atur hak akses Perusahaan”.",
	}},
	{AccountSetupAccess, Def{
		Scope: Group, Module: modulePeople, Level: LevelAction, Label: labelAccess, Requires: []Key{AccountSetupRead},
		Help: helpAccess,
	}},
	{AccountSetupResetFactor, Def{
		Scope: Group, Module: modulePeople, Level: LevelAction, Label: "Atur Ulang Verifikasi", Requires: []Key{AccountSetupRead},
		Help: "Menghapus verifikasi dua langkah orang yang kehilangan ponselnya.",
	}},
	{AccountSetupExport, Def{
		Scope: Group, Module: modulePeople, Level: LevelAction, Label: labelExport, Requires: []Key{AccountSetupRead},
		Help: helpExportPeople,
	}},
	{GroupRoleRead, Def{Scope: Group, Module: moduleGroupRoles, Level: LevelRead, Label: labelRead}},
	{GroupRoleWrite, Def{
		Scope: Group, Module: moduleGroupRoles, Level: LevelWrite, Label: labelWrite, Requires: []Key{GroupRoleRead},
		Help: "Menambah Role Grup dan mengubah namanya.",
	}},
	{GroupRoleDelete, Def{
		Scope: Group, Module: moduleGroupRoles, Level: LevelAction, Label: labelDelete, Requires: []Key{GroupRoleRead},
		Help: "Menghapus Role Grup yang tidak dipakai.",
	}},
	{GroupRoleGrant, Def{
		Scope: Group, Module: moduleGroupRoles, Level: LevelAction, Label: labelGrant, Requires: []Key{GroupRoleRead},
		Help: "Hanya dapat memberi dan mencabut hak akses Grup yang juga dimiliki sendiri.",
	}},
}
