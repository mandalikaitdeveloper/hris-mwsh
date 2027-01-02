package location

import (
	"hris/api/internal/platform/csvfile"
	"hris/api/internal/platform/report"
)

// The columns of the CSV import of Locations (docs/modules/location/api.md → Columns). The template, the reader, the
// help on the upload page, and the CSV of the rows all read this one list.

const (
	colCompany   = "Kode Perusahaan"
	colCode      = "Kode"
	colName      = "Nama"
	colAddress   = "Alamat"
	colKind      = "Jenis"
	colPostal    = "Kode Pos"
	colDistrict  = "Kecamatan"
	colVillage   = "Kelurahan"
	colZone      = "Zona Waktu"
	colPhone     = "Telepon"
	colLatitude  = "Latitude"
	colLongitude = "Longitude"
	colRadius    = "Radius"
	// colReason is in the CSV of the rows only. An upload ignores it, so a corrected file goes back in.
	colReason = "Alasan"

	templateName = "template-location"
)

// importMode is one of the two addresses of the import. Only the Group mode names the Company of each row.
type importMode uint8

const (
	companyImport importMode = iota
	groupImport
)

// importColumns returns the columns of the template of one mode, in their order.
func importColumns(mode importMode) []LocationImportColumnDTO {
	column := func(name string, required bool, example, help string) LocationImportColumnDTO {
		return LocationImportColumnDTO{Name: name, Required: required, Example: example, Help: help}
	}
	columns := []LocationImportColumnDTO{
		column(colCode, true, "JKT-01", "Maksimal 20 karakter. Unik di dalam Perusahaan."),
		column(colName, true, "Kantor Pusat", "Maksimal 200 karakter. Unik di dalam Perusahaan."),
		column(colAddress, true, "Jalan Contoh 1", "Maksimal 500 karakter."),
		column(colKind, true, "Kantor", "Kantor, Outlet, Gudang, Pabrik, atau Lainnya."),
		column(colPostal, true, "55271", "5 angka, dan harus kode pos di kecamatan tersebut."),
		column(colDistrict, true, "Gedongtengen", "Nama kecamatan. Awalan \"Kec.\" boleh ditulis."),
		column(colVillage, false, "Sosromenduran", "Nama kelurahan atau desa di kecamatan tersebut."),
		column(colZone, false, "WIB", "WIB, WITA, atau WIT. Kosong pada Lokasi baru: sesuai provinsi."),
		column(colPhone, false, "0274-123456", "Maksimal 30 karakter. Format kolom ini sebagai teks."),
		column(colLatitude, false, "-7,792", "Isi bersama Longitude. Titik harus di Indonesia."),
		column(colLongitude, false, "110,365", "Isi bersama Latitude."),
		column(colRadius, false, "100", "50 sampai 1000 meter. Hanya dengan titik. Kosong pada titik baru: 100."),
	}
	if mode == companyImport {
		return columns
	}
	code := column(colCompany, true, "PTA", "Kode Perusahaan yang aktif.")
	return append([]LocationImportColumnDTO{code}, columns...)
}

// fileColumns is the column list as csvfile reads it.
func fileColumns(mode importMode) []csvfile.Column {
	columns := importColumns(mode)
	out := make([]csvfile.Column, len(columns))
	for i, column := range columns {
		out[i] = csvfile.Column{Name: column.Name, Required: column.Required}
	}
	return out
}

// templateFile is the header row of the mode, without an example row: people import it by mistake.
func templateFile(mode importMode) (*report.File, error) {
	var table report.Table
	for _, column := range importColumns(mode) {
		table.Columns = append(table.Columns, report.Heading{Key: column.Name, Label: column.Name})
	}
	return report.NewFile(templateName, table)
}
