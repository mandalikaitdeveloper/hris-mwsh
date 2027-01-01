// Package pagination builds keyset pages over (sort column, id) (D05, D10).
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/apierror"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Kind is the type of a sort column. A cursor with another type is refused before it reaches PostgreSQL.
type Kind int

const (
	Text Kind = iota
	Time
	Int
)

// Column is one allowed sort column. SQL is a constant of the repository, never input.
type Column struct {
	Key  string
	SQL  string
	Kind Kind
}

// Sort is a checked sort order.
type Sort struct {
	Column Column
	Desc   bool
}

func (s Sort) name() string {
	if s.Desc {
		return "-" + s.Column.Key
	}
	return s.Column.Key
}

// ParseSort reads "name" or "-name" against the whitelist.
func ParseSort(raw string, allowed []Column, fallback Sort) (Sort, error) {
	if raw == "" {
		return fallback, nil
	}
	key, desc := strings.CutPrefix(raw, "-")
	for _, column := range allowed {
		if column.Key == key {
			return Sort{Column: column, Desc: desc}, nil
		}
	}
	return Sort{}, invalid("query.sort")
}

type cursor struct {
	Sort  string    `json:"s"`
	Value string    `json:"v"`
	ID    uuid.UUID `json:"i"`
}

// Seek is the checked start of a page. The zero value starts at the first row.
type Seek struct {
	set   bool
	value any
	id    uuid.UUID
}

// ParseCursor reads the opaque cursor. It is valid only with the sort that made it.
func ParseCursor(raw string, sort Sort) (Seek, error) {
	if raw == "" {
		return Seek{}, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return Seek{}, invalid("query.cursor")
	}
	var c cursor
	if err := json.Unmarshal(data, &c); err != nil || c.Sort != sort.name() {
		return Seek{}, invalid("query.cursor")
	}
	value, err := decode(c.Value, sort.Column.Kind)
	if err != nil {
		return Seek{}, invalid("query.cursor")
	}
	return Seek{set: true, value: value, id: c.ID}, nil
}

func decode(raw string, kind Kind) (any, error) {
	switch kind {
	case Time:
		return time.Parse(time.RFC3339Nano, raw)
	case Int:
		return strconv.ParseInt(raw, 10, 64)
	default:
		if strings.ContainsRune(raw, 0) { // PostgreSQL text holds no NUL
			return nil, strconv.ErrSyntax
		}
		return raw, nil
	}
}

// Finish adds the cursor condition, the order, and the limit to a query that ends in a WHERE clause.
// It reads one row more than the page to know whether a next page exists.
func Finish(sql string, args pgx.NamedArgs, sort Sort, seek Seek, limit int) string {
	compare, direction := ">", "ASC"
	if sort.Desc {
		compare, direction = "<", "DESC"
	}
	var b strings.Builder
	b.WriteString(sql)
	if seek.set {
		// The row comparison keeps rows with equal sort values: none is skipped or repeated.
		b.WriteString(" AND (" + sort.Column.SQL + ", id) " + compare + " (@seek_value, @seek_id)")
		args["seek_value"], args["seek_id"] = seek.value, seek.id
	}
	b.WriteString(" ORDER BY " + sort.Column.SQL + " " + direction + ", id " + direction + " LIMIT @limit")
	args["limit"] = limit + 1
	return b.String()
}

// CursorPage is the body of every list answer.
type CursorPage[T any] struct {
	Items      []T     `json:"items" nullable:"false"`
	NextCursor *string `json:"next_cursor" doc:"Opaque. Null on the last page"`
}

// Page cuts the extra row and makes the next cursor. position returns the sort value and the id of a row.
func Page[R, T any](rows []R, limit int, sort Sort, position func(R) (any, uuid.UUID), toDTO func(R) T) (CursorPage[T], error) {
	page := CursorPage[T]{Items: make([]T, 0, min(len(rows), limit))}
	if len(rows) > limit {
		rows = rows[:limit]
		value, id := position(rows[limit-1])
		next, err := encode(sort, value, id)
		if err != nil {
			return CursorPage[T]{}, err
		}
		page.NextCursor = &next
	}
	for _, row := range rows {
		page.Items = append(page.Items, toDTO(row))
	}
	return page, nil
}

func encode(sort Sort, value any, id uuid.UUID) (string, error) {
	var text string
	switch v := value.(type) {
	case time.Time:
		text = v.UTC().Format(time.RFC3339Nano)
	case int64:
		text = strconv.FormatInt(v, 10)
	case string:
		text = v
	default:
		return "", strconv.ErrSyntax
	}
	data, err := json.Marshal(cursor{Sort: sort.name(), Value: text, ID: id})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

// EscapeLike makes a search text literal inside an ILIKE pattern.
func EscapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

func invalid(path string) error {
	return apierror.ValidationFailed(apierror.Detail{Path: path, Code: "invalid", Message: "nilai tidak valid"})
}
