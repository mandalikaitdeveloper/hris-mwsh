package location

import (
	"strings"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"hris/api/internal/modules/location/internal/store"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/geozone"
)

// LocationDTO is one Location, in the list and alone.
type LocationDTO struct {
	ID               uuid.UUID      `json:"id"`
	Code             string         `json:"code"`
	Name             string         `json:"name"`
	Kind             string         `json:"kind" enum:"office,store,warehouse,factory,other"`
	Address          string         `json:"address"`
	DistrictCode     string         `json:"district_code"`
	DistrictName     string         `json:"district_name"`
	RegencyName      string         `json:"regency_name"`
	ProvinceName     string         `json:"province_name"`
	ProvinceTimeZone string         `json:"province_time_zone" doc:"The zone of the province, which time_zone can differ from"`
	VillageCode      *string        `json:"village_code" doc:"Null without a village"`
	VillageName      *string        `json:"village_name" doc:"Null without a village"`
	PostalCode       *string        `json:"postal_code" doc:"Null without a postal code"`
	Phone            *string        `json:"phone" doc:"Phone of the workplace, or null"`
	Point            *LocationPoint `json:"point" doc:"Null without a point"`
	TimeZone         string         `json:"time_zone"`
	Status           string         `json:"status" enum:"active,inactive"`
	Version          int32          `json:"version" doc:"Send it back with the next change"`
}

// TransformSchema and the one of LocationInput give time_zone its closed list from geozone, the only place that names
// a zone (D18).
// The answer also says that point can be null.
func (LocationDTO) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	return listZones(orNull(schema, "point"), "time_zone", "province_time_zone")
}

// orNull says that an object field can be null: Huma shows a struct that is a pointer as a plain object.
func orNull(schema *huma.Schema, field string) *huma.Schema {
	object := schema.Properties[field]
	schema.Properties[field] = &huma.Schema{
		Description: object.Description,
		AnyOf:       []*huma.Schema{{Ref: object.Ref}, {Type: "null"}},
	}
	return schema
}

// TransformSchema also serves LocationChange, which embeds the input. The point takes null by an inline copy of the
// schema of LocationPoint: with anyOf, an error inside the point would answer at the path point.
// The list of time_zone holds no null, because the document must hold no null value (TestTheDocumentHoldsNoNullValue).
func (LocationInput) TransformSchema(registry huma.Registry, schema *huma.Schema) *huma.Schema {
	ref := schema.Properties["point"]
	point := *registry.SchemaFromRef(ref.Ref)
	point.Nullable, point.Description = true, ref.Description
	schema.Properties["point"] = &point
	return listZones(schema, "time_zone")
}

func listZones(schema *huma.Schema, fields ...string) *huma.Schema {
	for _, field := range fields {
		zone := schema.Properties[field]
		zone.Enum = []any{string(geozone.WIB), string(geozone.WITA), string(geozone.WIT)}
		zone.PrecomputeMessages()
	}
	return schema
}

// PlaceDTO is one result of the address search.
type PlaceDTO struct {
	Label     string  `json:"label"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// PlaceList holds the results of one search.
type PlaceList struct {
	Items []PlaceDTO `json:"items" nullable:"false" doc:"At most 5"`
}

// PlaceAtDTO is what the address service and the own regions say about a point (BR30).
type PlaceAtDTO struct {
	Address *string    `json:"address" doc:"Street and house number, or null"`
	Region  *RegionDTO `json:"region" doc:"Null without one clear district"`
}

// TransformSchema says that region can be null.
func (PlaceAtDTO) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	return orNull(schema, "region")
}

// RegionDTO is one district or village with the levels above it.
type RegionDTO struct {
	ProvinceCode string  `json:"province_code"`
	ProvinceName string  `json:"province_name"`
	RegencyCode  string  `json:"regency_code"`
	RegencyName  string  `json:"regency_name"`
	DistrictCode string  `json:"district_code"`
	DistrictName string  `json:"district_name"`
	VillageCode  *string `json:"village_code"`
	VillageName  *string `json:"village_name"`
	PostalCode   *string `json:"postal_code"`
	TimeZone     string  `json:"time_zone"`
}

// TransformSchema gives time_zone its closed list, as for a Location (D18).
func (RegionDTO) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	return listZones(schema, "time_zone")
}

// RegionList holds the results of one search.
type RegionList struct {
	Items []RegionDTO `json:"items" nullable:"false" doc:"At most 20"`
}

// LocationPoint is the point of a Location with its radius. All three values exist, or none (BR5, BR6).
type LocationPoint struct {
	Latitude  float64 `json:"latitude" minimum:"-90" maximum:"90"`
	Longitude float64 `json:"longitude" minimum:"-180" maximum:"180"`
	RadiusM   int32   `json:"radius_m" minimum:"50" maximum:"1000"`
}

// LocationInput holds the fields of a Location that a person chooses. It is the body of a new one.
type LocationInput struct {
	Code         string         `json:"code" minLength:"1" maxLength:"20" doc:"Unique in the Company, without a difference of capitals"`
	Name         string         `json:"name" minLength:"1" maxLength:"200" doc:"Unique in the Company, without a difference of capitals"`
	Kind         string         `json:"kind" enum:"office,store,warehouse,factory,other"`
	Address      string         `json:"address" minLength:"1" maxLength:"500"`
	DistrictCode string         `json:"district_code" minLength:"1" maxLength:"8" doc:"A district of the list of regions"`
	VillageCode  *string        `json:"village_code,omitempty" nullable:"true" maxLength:"13" doc:"null or missing means no village"`
	PostalCode   *string        `json:"postal_code,omitempty" nullable:"true" pattern:"^[0-9]{5}$" doc:"null or missing means the code of the village"`
	Phone        *string        `json:"phone,omitempty" nullable:"true" maxLength:"30" doc:"An empty text or null means no phone"`
	Point        *LocationPoint `json:"point,omitempty" doc:"null or missing means no point"`
	TimeZone     *string        `json:"time_zone,omitempty" nullable:"true" doc:"null or missing means the zone of the province"`
}

// Resolve trims each text, refuses one of spaces only, and refuses a control character. The tags already reported a
// missing or an empty one.
func (in *LocationInput) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	var errs []error
	for _, field := range []struct {
		name  string
		value *string
	}{{"code", &in.Code}, {"name", &in.Name}, {"address", &in.Address}} {
		sent := *field.value
		*field.value = strings.TrimSpace(sent)
		if *field.value == "" && sent != "" {
			errs = append(errs, apierror.Required(path.With(field.name)))
			continue
		}
		line := *field.value
		// An address has several lines.
		if field.name == "address" {
			line = strings.ReplaceAll(line, "\n", " ")
		}
		errs = append(errs, apierror.CheckText(path.With(field.name), line)...)
	}
	if in.Phone != nil {
		phone := strings.TrimSpace(*in.Phone)
		errs = append(errs, apierror.CheckText(path.With("phone"), phone)...)
		in.Phone = optional(phone)
	}
	return errs
}

// LocationChange replaces every field, because the region, the postal code, and the zone depend on each other.
type LocationChange struct {
	LocationInput
	Version int32 `json:"version" minimum:"1" doc:"The version that the form read"`
}

// LocationVersionInput is the body of a change of the status.
type LocationVersionInput struct {
	Version int32 `json:"version" minimum:"1" doc:"The version that the page read"`
}

// ListInput holds the query of the list.
type ListInput struct {
	Q      string `query:"q" maxLength:"64" doc:"Start of the name or of the code"`
	Kind   string `query:"kind" enum:"office,store,warehouse,factory,other"`
	Status string `query:"status" enum:"active,inactive"`
	Sort   string `query:"sort" enum:"name,-name" default:"name"`
	Cursor string `query:"cursor" maxLength:"2048" doc:"next_cursor of the page before"`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
}

// Resolve trims the search text and checks what is left.
func (in *ListInput) Resolve(huma.Context) []error {
	in.Q = strings.TrimSpace(in.Q)
	return apierror.CheckText("query.q", in.Q)
}

func toDTO(row store.GetLocationRow) LocationDTO {
	out := LocationDTO{
		ID: row.ID, Code: row.Code, Name: row.Name, Kind: row.Kind, Address: row.Address,
		DistrictCode: row.DistrictCode, DistrictName: row.DistrictName, RegencyName: row.RegencyName,
		ProvinceName: row.ProvinceName, ProvinceTimeZone: row.ProvinceTimeZone,
		VillageCode: row.VillageCode, VillageName: row.VillageName, PostalCode: row.PostalCode, Phone: row.Phone,
		TimeZone: row.TimeZone, Status: row.Status, Version: row.Version,
	}
	// The table holds all three values or none.
	if row.Latitude != nil && row.Longitude != nil && row.RadiusM != nil {
		out.Point = &LocationPoint{Latitude: *row.Latitude, Longitude: *row.Longitude, RadiusM: *row.RadiusM}
	}
	return out
}

// optional stores an empty text as NULL.
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// columns splits a point into its three columns.
func (p *LocationPoint) columns() (latitude, longitude *float64, radius *int32) {
	if p == nil {
		return nil, nil, nil
	}
	return &p.Latitude, &p.Longitude, &p.RadiusM
}
