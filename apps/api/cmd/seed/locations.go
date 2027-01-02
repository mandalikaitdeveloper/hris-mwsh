package main

import "uuid"

// seedLocation is a work location. The codes of the region are rows of the migration data, which give the zone and the
// postal code. All names, addresses, and phone numbers are invented.
type seedLocation struct {
	id                        uuid.UUID
	company                   seedCompany
	code, name, kind, address string
	district, village         string
	phone, status             string
	point                     *seedPoint // lies in the zone of the district
}

type seedPoint struct {
	latitude, longitude float64
	radiusM             int
}

var seedLocations = []seedLocation{
	{
		id: fixedID("71"), company: companySatu, code: "JKT-01", name: "Outlet Contoh Jakarta", kind: "store",
		address: "Jalan Contoh Merdeka No. 1", district: "31.71.01", village: "31.71.01.1001",
		phone: "(021) 0000-0001", status: "active",
		point: &seedPoint{latitude: -6.171, longitude: 106.817, radiusM: 100},
	},
	{
		id: fixedID("72"), company: companySatu, code: "MKS-01", name: "Gudang Contoh Makassar", kind: "warehouse",
		address: "Jalan Contoh Pergudangan No. 2", district: "73.71.09", village: "73.71.09.1001",
		phone: "(0411) 000-002", status: "active",
	},
	{
		id: fixedID("73"), company: companySatu, code: "JYP-01", name: "Pabrik Contoh Sentani", kind: "factory",
		address: "Jalan Contoh Industri No. 3", district: "91.03.01", village: "91.03.01.1001",
		phone: "(0967) 000-003", status: "inactive",
		point: &seedPoint{latitude: -2.572, longitude: 140.515, radiusM: 250},
	},
	{
		id: fixedID("74"), company: companyDua, code: "DPS-01", name: "Kantor Contoh Kuta", kind: "office",
		address: "Jalan Contoh Pantai No. 4", district: "51.03.01", village: "51.03.01.1002",
		phone: "(0361) 000-004", status: "active",
		point: &seedPoint{latitude: -8.722, longitude: 115.172, radiusM: 100},
	},
	{
		id: fixedID("75"), company: companyDua, code: "YOG-01", name: "Outlet Contoh Yogyakarta", kind: "store",
		address: "Jalan Contoh Pasar No. 5", district: "34.71.05", village: "34.71.05.1001",
		phone: "(0274) 000-005", status: "active",
	},
}
