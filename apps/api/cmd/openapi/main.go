// Command openapi writes the contract. It needs no database: nothing connects before the first request.
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"

	"hris/api/internal/app"
)

func main() {
	if err := run("openapi.json"); err != nil {
		log.Fatal(err)
	}
}

func run(path string) error {
	a, err := app.New(app.Deps{})
	if err != nil {
		return err
	}
	raw, err := json.Marshal(a.API.OpenAPI())
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return err
	}
	out.WriteByte('\n')
	return os.WriteFile(path, out.Bytes(), 0o600)
}
