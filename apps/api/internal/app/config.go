package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/holidayfeed"
	"hris/api/internal/platform/sealed"
)

const (
	keyBytes        = 32 // of each key; a sealed key has exactly this length, a hash key at least
	webSecretLength = 32
)

// Config holds the environment of the API and the worker. A secret never has a default, and no error holds a value
// of the environment (S04).
type Config struct {
	Addr        string
	DatabaseURL string
	RedisURL    string
	MaxConns    int32
	Drain       time.Duration
	LogJSON     bool

	// Sealed encrypts what the database keeps and the API reads again.
	Sealed          *sealed.Box
	RecoveryCodeKey []byte
	RateLimitKey    []byte
	// EmployeeSealed encrypts the identity and bank numbers of Employees, and EmployeeDigester finds equal ones
	// (ADR 0016). Their keys serve no other purpose, so one leaked key opens one kind of data.
	EmployeeSealed   *sealed.Box
	EmployeeDigester *sealed.Digester
	// FileStorage is nil when no variable of it is set: an upload then answers 503.
	FileStorage filestore.Storage
	// Holidays asks the two outside sources of holidays. A source without its address is off.
	Holidays *holidayfeed.Client
	// WebServerSecret proves that the web server sends the address of a client.
	WebServerSecret string
	// Geocoder holds the optional settings of the address search. New checks them.
	Geocoder geocode.Config
}

// environment reads variables and keeps every fault, so one start names them all.
type environment struct {
	faults []error
	keys   []namedKey
}

// namedKey remembers which variable held a key, for refuseReuse.
type namedKey struct {
	variable string
	key      []byte
}

func (e *environment) fail(name, reason string) {
	e.faults = append(e.faults, fmt.Errorf("%s %s", name, reason))
}

func (e *environment) need(name string) string {
	value := os.Getenv(name)
	if value == "" {
		e.fail(name, "is not set")
	}
	return value
}

// key reads a base64 key of at least keyBytes.
func (e *environment) key(name string) []byte {
	raw := e.need(name)
	if raw == "" {
		return nil
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) < keyBytes {
		e.fail(name, fmt.Sprintf("is not a base64 key of at least %d bytes", keyBytes))
		return nil
	}
	e.keys = append(e.keys, namedKey{name, key})
	return key
}

// digester reads the key of a digest.
func (e *environment) digester(name string) *sealed.Digester {
	key := e.key(name)
	if key == nil {
		return nil
	}
	digester, err := sealed.NewDigester(key)
	if err != nil {
		e.fail(name, "is not a key of a digest")
	}
	return digester
}

// refuseReuse names each of the given variables that holds a key of another variable.
func (e *environment) refuseReuse(variables ...string) {
	for _, own := range e.keys {
		if !slices.Contains(variables, own.variable) {
			continue
		}
		for _, other := range e.keys {
			if other.variable != own.variable && bytes.Equal(other.key, own.key) {
				e.fail(own.variable, "repeats a key of "+other.variable)
			}
		}
	}
}

// box reads the keys, "<number>:<base64 of 32 bytes>" separated by commas, and the number of the current one.
func (e *environment) box(keysName, currentName string) *sealed.Box {
	list, current := e.need(keysName), e.need(currentName)
	if list == "" || current == "" {
		return nil
	}
	keys := map[byte][]byte{}
	for entry := range strings.SplitSeq(list, ",") {
		number, encoded, found := strings.Cut(entry, ":")
		n, numberErr := strconv.ParseUint(number, 10, 8)
		key, keyErr := base64.StdEncoding.DecodeString(encoded)
		if !found || numberErr != nil || keyErr != nil || len(key) != keyBytes {
			e.fail(keysName, "needs entries of the form <number 0 to 255>:<base64 of 32 bytes>")
			return nil
		}
		if _, twice := keys[byte(n)]; twice {
			e.fail(keysName, "holds one number twice")
			return nil
		}
		keys[byte(n)] = key
		e.keys = append(e.keys, namedKey{keysName, key})
	}
	n, err := strconv.ParseUint(current, 10, 8)
	if err != nil {
		e.fail(currentName, "is not a number from 0 to 255")
		return nil
	}
	// Every key has the right length here, so the only fault that is left is a current number without a key.
	box, err := sealed.New(byte(n), keys)
	if err != nil {
		e.fail(currentName, "names no key of "+keysName)
	}
	return box
}

func (e *environment) maxConns() int32 {
	raw := os.Getenv("DB_MAX_CONNS")
	if raw == "" {
		return 10
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || n < 1 {
		e.fail("DB_MAX_CONNS", "is not a positive number")
	}
	return int32(n)
}

func (e *environment) drain() time.Duration {
	raw := os.Getenv("API_DRAIN")
	if raw == "" {
		return 0
	}
	drain, err := time.ParseDuration(raw)
	if err != nil || drain < 0 {
		e.fail("API_DRAIN", "is not a duration such as 5s")
	}
	return drain
}

// fileStorage reads the FILE_STORAGE_* variables. All of them or none: a part is a mistake.
func (e *environment) fileStorage() filestore.Storage {
	names := []string{
		"FILE_STORAGE_ENDPOINT", "FILE_STORAGE_REGION", "FILE_STORAGE_BUCKET", "FILE_STORAGE_ACCESS_KEY",
		"FILE_STORAGE_SECRET_KEY",
	}
	if !slices.ContainsFunc(names, func(name string) bool { return os.Getenv(name) != "" }) {
		return nil
	}
	config := filestore.S3Config{
		Endpoint: e.need(names[0]), Region: e.need(names[1]), Bucket: e.need(names[2]),
		AccessKey: e.need(names[3]), SecretKey: e.need(names[4]),
	}
	if config.Endpoint != "" && !safeEndpoint(config.Endpoint) {
		e.fail(names[0], "is not an https address, or an http address of this machine")
	}
	return filestore.NewS3(config)
}

// safeEndpoint keeps the files off a network without encryption.
func safeEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	local := u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" || u.Hostname() == "localhost"
	return u.Scheme == "https" || u.Scheme == "http" && local
}

// holidays reads the addresses of both holiday sources. New checks them and names a wrong one.
func (e *environment) holidays() *holidayfeed.Client {
	client, err := holidayfeed.New(holidayfeed.Config{
		NationalURL: os.Getenv("HOLIDAY_NATIONAL_URL"), CalendarURL: os.Getenv("HOLIDAY_CALENDAR_URL"),
	})
	if err != nil {
		e.faults = append(e.faults, err)
	}
	return client
}

// LoadConfig reads the environment and names every missing or bad variable at once.
func LoadConfig() (Config, error) {
	var env environment
	config := Config{
		Addr:            os.Getenv("API_ADDR"),
		DatabaseURL:     env.need("DATABASE_URL"),
		RedisURL:        env.need("REDIS_URL"),
		MaxConns:        env.maxConns(),
		Drain:           env.drain(),
		LogJSON:         os.Getenv("LOG_FORMAT") == "json",
		Sealed:          env.box("SEALED_KEYS", "SEALED_KEY_CURRENT"),
		RecoveryCodeKey: env.key("RECOVERY_CODE_KEY"),
		RateLimitKey:    env.key("RATE_LIMIT_KEY"),
		WebServerSecret: env.need("WEB_SERVER_SECRET"),
		FileStorage:     env.fileStorage(),
		Geocoder:        geocode.Config{URL: os.Getenv("GEOCODER_URL"), UserAgent: os.Getenv("GEOCODER_USER_AGENT")},

		EmployeeSealed:   env.box("EMPLOYEE_SEALED_KEYS", "EMPLOYEE_SEALED_KEY_CURRENT"),
		EmployeeDigester: env.digester("EMPLOYEE_DIGEST_KEY"),
		Holidays:         env.holidays(),
	}
	env.refuseReuse("EMPLOYEE_SEALED_KEYS", "EMPLOYEE_DIGEST_KEY")
	if config.Addr == "" {
		config.Addr = "127.0.0.1:3200"
	}
	if config.WebServerSecret != "" && len(config.WebServerSecret) < webSecretLength {
		env.fail("WEB_SERVER_SECRET", fmt.Sprintf("needs at least %d characters", webSecretLength))
	}
	return config, errors.Join(env.faults...)
}
