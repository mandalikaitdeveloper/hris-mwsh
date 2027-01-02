package app_test

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/geocode"
	"hris/api/internal/platform/holidayfeed"
	"hris/api/internal/platform/sealed"
)

// keyOf is a base64 key of n bytes that nothing outside the test uses.
func keyOf(n int, fill byte) string {
	return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(string(rune(fill)), n)))
}

// validEnvironment sets every variable, so a test breaks exactly one of them.
func validEnvironment(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"DATABASE_URL":       "postgres://hris_app@127.0.0.1:5432/contoh",
		"REDIS_URL":          "redis://127.0.0.1:6379/7",
		"API_ADDR":           "",
		"DB_MAX_CONNS":       "",
		"LOG_FORMAT":         "",
		"API_DRAIN":          "",
		"SEALED_KEYS":        "1:" + keyOf(32, 'a') + ",2:" + keyOf(32, 'b'),
		"SEALED_KEY_CURRENT": "2",
		"RECOVERY_CODE_KEY":  keyOf(32, 'r'),
		"RATE_LIMIT_KEY":     keyOf(48, 'l'),
		"WEB_SERVER_SECRET":  strings.Repeat("w", 32),

		"EMPLOYEE_SEALED_KEYS":        "3:" + keyOf(32, 'c') + ",4:" + keyOf(32, 'd'),
		"EMPLOYEE_SEALED_KEY_CURRENT": "4",
		"EMPLOYEE_DIGEST_KEY":         keyOf(32, 'e'),

		"FILE_STORAGE_ENDPOINT":   "",
		"FILE_STORAGE_REGION":     "",
		"FILE_STORAGE_BUCKET":     "",
		"FILE_STORAGE_ACCESS_KEY": "",
		"FILE_STORAGE_SECRET_KEY": "",

		"HOLIDAY_NATIONAL_URL": "",
		"HOLIDAY_CALENDAR_URL": "",
	} {
		t.Setenv(name, value)
	}
}

func TestAValidEnvironmentGivesTheDefaultsAndTheKeys(t *testing.T) {
	validEnvironment(t)

	config, err := app.LoadConfig()

	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:3200", config.Addr)
	require.Equal(t, int32(10), config.MaxConns)
	require.Zero(t, config.Drain)
	require.False(t, config.LogJSON)
	require.Equal(t, []byte(strings.Repeat("r", 32)), config.RecoveryCodeKey)
	require.Equal(t, []byte(strings.Repeat("l", 48)), config.RateLimitKey)
	require.Equal(t, strings.Repeat("w", 32), config.WebServerSecret)

	at := sealed.Place{Table: "t", Column: "c", ID: "i"}
	value := config.Sealed.Seal([]byte("rahasia"), at)
	require.Equal(t, byte(2), value[0], "the current key number seals")

	value = config.EmployeeSealed.Seal([]byte("rahasia"), at)
	require.Equal(t, byte(4), value[0], "the box of the employee data has its own keys")
	_, err = config.Sealed.Open(value, at)
	require.ErrorIs(t, err, sealed.ErrNotOpened)

	want, err := sealed.NewDigester([]byte(strings.Repeat("e", 32)))
	require.NoError(t, err)
	number := sealed.Number{Kind: "nik", Value: "0000000000000001"}
	require.Equal(t, want.Digest(number), config.EmployeeDigester.Digest(number))
}

// One leaked key must not open the data of another purpose.
func TestAKeyOfTheEmployeeDataIsNotUsedTwice(t *testing.T) {
	const box, digest = "EMPLOYEE_SEALED_KEYS", "EMPLOYEE_DIGEST_KEY"
	for _, test := range []struct {
		name, variable, value, other string
	}{
		{"the box repeats the current key of the other box", box, "4:" + keyOf(32, 'b'), "SEALED_KEYS"},
		{"the box repeats an old key of the other box", box, "3:" + keyOf(32, 'a') + ",4:" + keyOf(32, 'd'), "SEALED_KEYS"},
		{"the box repeats the recovery key", box, "4:" + keyOf(32, 'r'), "RECOVERY_CODE_KEY"},
		{"the box repeats the digest key", box, "4:" + keyOf(32, 'e'), digest},
		{"the digest repeats a key of the other box", digest, keyOf(32, 'a'), "SEALED_KEYS"},
		{"the digest repeats the recovery key", digest, keyOf(32, 'r'), "RECOVERY_CODE_KEY"},
		{"the digest repeats the rate limit key", digest, keyOf(48, 'l'), "RATE_LIMIT_KEY"},
		{"the digest repeats a key of its box", digest, keyOf(32, 'c'), box},
	} {
		t.Run(test.name, func(t *testing.T) {
			validEnvironment(t)
			t.Setenv(test.variable, test.value)

			_, err := app.LoadConfig()

			require.Error(t, err)
			require.Regexp(t, "(?m)^"+test.variable+" repeats a key of "+test.other+"$", err.Error())
			for entry := range strings.SplitSeq(test.value, ",") {
				_, key, numbered := strings.Cut(entry, ":")
				if !numbered {
					key = entry
				}
				require.NotContains(t, err.Error(), key)
			}
		})
	}
}

func TestOptionalVariablesOverrideTheDefaults(t *testing.T) {
	validEnvironment(t)
	t.Setenv("API_ADDR", "127.0.0.1:4000")
	t.Setenv("DB_MAX_CONNS", "25")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("API_DRAIN", "5s")

	config, err := app.LoadConfig()

	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:4000", config.Addr)
	require.Equal(t, int32(25), config.MaxConns)
	require.True(t, config.LogJSON)
	require.Equal(t, 5*time.Second, config.Drain)
}

func TestAMissingOrBadVariableStopsTheStartAndNamesItOnly(t *testing.T) {
	short := keyOf(31, 's')
	for _, test := range []struct {
		name, variable, value string
	}{
		{"no database url", "DATABASE_URL", ""},
		{"no redis url", "REDIS_URL", ""},
		{"no sealed keys", "SEALED_KEYS", ""},
		{"a sealed key without a number", "SEALED_KEYS", keyOf(32, 'z')},
		{"a sealed key number that is no number", "SEALED_KEYS", "satu:" + keyOf(32, 'z')},
		{"a sealed key number above a byte", "SEALED_KEYS", "256:" + keyOf(32, 'z')},
		{"a sealed key that is not base64", "SEALED_KEYS", "2:bukan-base64!!"},
		{"a short sealed key", "SEALED_KEYS", "2:" + short},
		{"a long sealed key", "SEALED_KEYS", "2:" + keyOf(33, 'z')},
		{"a sealed key number twice", "SEALED_KEYS", "2:" + keyOf(32, 'y') + ",2:" + keyOf(32, 'z')},
		{"no current key number", "SEALED_KEY_CURRENT", ""},
		{"a current key number that is no number", "SEALED_KEY_CURRENT", "dua-puluh"},
		{"a current key number without a key", "SEALED_KEY_CURRENT", "77"},
		{"no recovery key", "RECOVERY_CODE_KEY", ""},
		{"a short recovery key", "RECOVERY_CODE_KEY", short},
		{"a recovery key that is not base64", "RECOVERY_CODE_KEY", "bukan-base64!!"},
		{"no rate limit key", "RATE_LIMIT_KEY", ""},
		{"a short rate limit key", "RATE_LIMIT_KEY", short},
		{"no employee keys", "EMPLOYEE_SEALED_KEYS", ""},
		{"a short employee key", "EMPLOYEE_SEALED_KEYS", "4:" + short},
		{"an employee key without a number", "EMPLOYEE_SEALED_KEYS", keyOf(32, 'z')},
		{"no current employee key number", "EMPLOYEE_SEALED_KEY_CURRENT", ""},
		{"a current employee key number that is no number", "EMPLOYEE_SEALED_KEY_CURRENT", "dua-puluh"},
		{"a current employee key number without a key", "EMPLOYEE_SEALED_KEY_CURRENT", "77"},
		{"no digest key", "EMPLOYEE_DIGEST_KEY", ""},
		{"a short digest key", "EMPLOYEE_DIGEST_KEY", short},
		{"a digest key that is not base64", "EMPLOYEE_DIGEST_KEY", "bukan-base64!!"},
		{"no web server secret", "WEB_SERVER_SECRET", ""},
		{"a short web server secret", "WEB_SERVER_SECRET", strings.Repeat("q", 31)},
		{"a pool size of zero", "DB_MAX_CONNS", "0"},
		{"a pool size that is no number", "DB_MAX_CONNS", "banyak"},
		{"a drain that is no duration", "API_DRAIN", "sebentar"},
		{"a negative drain", "API_DRAIN", "-9s"},
	} {
		t.Run(test.name, func(t *testing.T) {
			validEnvironment(t)
			t.Setenv(test.variable, test.value)

			_, err := app.LoadConfig()

			require.Error(t, err)
			// Each fault starts with its variable. A fault of another variable can mention this one.
			require.Regexp(t, "(?m)^"+test.variable+" ", err.Error())
			if len(test.value) > 2 { // "0" and "77" can be a part of any text
				require.NotContains(t, err.Error(), test.value)
			}
		})
	}
}

func TestEveryMissingVariableIsNamedAtOnce(t *testing.T) {
	validEnvironment(t)
	names := []string{
		"DATABASE_URL", "REDIS_URL", "SEALED_KEYS", "SEALED_KEY_CURRENT", "RECOVERY_CODE_KEY", "RATE_LIMIT_KEY", "WEB_SERVER_SECRET",
		"EMPLOYEE_SEALED_KEYS", "EMPLOYEE_SEALED_KEY_CURRENT", "EMPLOYEE_DIGEST_KEY",
	}
	for _, name := range names {
		t.Setenv(name, "")
	}

	_, err := app.LoadConfig()

	for _, name := range names {
		require.ErrorContains(t, err, name)
	}
}

func storageEnvironment(t *testing.T) {
	t.Helper()
	validEnvironment(t)
	for name, value := range map[string]string{
		"FILE_STORAGE_ENDPOINT":   "http://127.0.0.1:9000",
		"FILE_STORAGE_REGION":     "us-east-1",
		"FILE_STORAGE_BUCKET":     "contoh",
		"FILE_STORAGE_ACCESS_KEY": "kunci-contoh",
		"FILE_STORAGE_SECRET_KEY": "rahasia-contoh",
	} {
		t.Setenv(name, value)
	}
}

func TestTheFileStorageIsOffWithoutItsVariablesAndOnWithAllOfThem(t *testing.T) {
	validEnvironment(t)
	config, err := app.LoadConfig()
	require.NoError(t, err)
	require.Nil(t, config.FileStorage)

	for _, endpoint := range []string{"http://127.0.0.1:9000", "http://localhost:9000", "https://storage.example"} {
		storageEnvironment(t)
		t.Setenv("FILE_STORAGE_ENDPOINT", endpoint)
		config, err = app.LoadConfig()
		require.NoError(t, err, endpoint)
		require.IsType(t, &filestore.S3{}, config.FileStorage, endpoint)
	}
}

func TestAPartOfTheFileStorageStopsTheStartAndNamesTheVariable(t *testing.T) {
	for _, name := range []string{
		"FILE_STORAGE_ENDPOINT", "FILE_STORAGE_REGION", "FILE_STORAGE_BUCKET", "FILE_STORAGE_ACCESS_KEY",
		"FILE_STORAGE_SECRET_KEY",
	} {
		storageEnvironment(t)
		t.Setenv(name, "")

		_, err := app.LoadConfig()

		require.Regexp(t, "(?m)^"+name+" ", err.Error())
		require.NotContains(t, err.Error(), "rahasia-contoh")
	}
}

// A signed address and the bytes of a file travel without encryption over http, so only the own machine may.
func TestTheFileStorageEndpointNeedsHTTPSOutsideThisMachine(t *testing.T) {
	for _, endpoint := range []string{"http://storage.example", "storage.example", "ftp://127.0.0.1", "https://"} {
		storageEnvironment(t)
		t.Setenv("FILE_STORAGE_ENDPOINT", endpoint)

		_, err := app.LoadConfig()

		require.Error(t, err, endpoint)
		require.Regexp(t, "(?m)^FILE_STORAGE_ENDPOINT ", err.Error())
		require.NotContains(t, err.Error(), endpoint)
	}
}

// ADR 0029: the two settings of the address search are optional.
func TestTheSettingsOfTheAddressSearchAreOptional(t *testing.T) {
	validEnvironment(t)
	t.Setenv("GEOCODER_URL", "")
	t.Setenv("GEOCODER_USER_AGENT", "")

	config, err := app.LoadConfig()
	require.NoError(t, err)
	require.Zero(t, config.Geocoder)

	t.Setenv("GEOCODER_URL", "https://pencarian.example.test")
	t.Setenv("GEOCODER_USER_AGENT", "contoh/1")
	config, err = app.LoadConfig()
	require.NoError(t, err)
	require.Equal(t, geocode.Config{URL: "https://pencarian.example.test", UserAgent: "contoh/1"}, config.Geocoder)
}

// S21: a wrong address of the search stops the start, and the error does not quote the value (S04).
func TestAWrongSettingOfTheAddressSearchStopsTheStart(t *testing.T) {
	_, err := app.New(app.Deps{Geocoder: geocode.Config{URL: "http://pencarian.example.test", UserAgent: "contoh/1"}})

	require.ErrorContains(t, err, "GEOCODER_URL")
	require.NotContains(t, err.Error(), "example.test")
}

// BR24: each source of holidays has its own optional address. Without it, that source is off.
func TestEachHolidaySourceIsOffWithoutItsAddress(t *testing.T) {
	ended, cancel := context.WithCancel(t.Context())
	cancel() // a source that is on then sends nothing
	for _, on := range []string{"", "HOLIDAY_NATIONAL_URL", "HOLIDAY_CALENDAR_URL"} {
		validEnvironment(t)
		if on != "" {
			t.Setenv(on, "https://libur.example/alamat")
		}

		config, err := app.LoadConfig()

		require.NoError(t, err)
		_, national := config.Holidays.National(ended, 2027)
		_, calendar := config.Holidays.Public(ended, 2027)
		require.Equal(t, on != "HOLIDAY_NATIONAL_URL", errors.Is(national, holidayfeed.ErrOff), on)
		require.Equal(t, on != "HOLIDAY_CALENDAR_URL", errors.Is(calendar, holidayfeed.ErrOff), on)
	}
}

// S21, S04: a wrong address stops the start, and the error names the variable only.
func TestAWrongAddressOfAHolidaySourceStopsTheStart(t *testing.T) {
	for _, name := range []string{"HOLIDAY_NATIONAL_URL", "HOLIDAY_CALENDAR_URL"} {
		validEnvironment(t)
		t.Setenv(name, "http://libur.example/alamat")

		_, err := app.LoadConfig()

		require.Error(t, err, name)
		require.Regexp(t, "(?m)^"+name+" ", err.Error())
		require.NotContains(t, err.Error(), "libur.example")
	}
}
