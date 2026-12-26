package packed

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/eclipses"
)

// EclipsesFile holds every eclipse of the years held.
const EclipsesFile = "eclipses.json"

// EncodeEclipses writes eclipses, one to a line.
func EncodeEclipses(all []eclipses.Eclipse) ([]byte, error) {
	var out bytes.Buffer
	for i, e := range all {
		raw, err := json.Marshal(e)
		if err != nil {
			return nil, err
		}
		if i == 0 {
			out.WriteString("[\n")
		} else {
			out.WriteString(",\n")
		}
		out.Write(raw)
	}
	out.WriteString("\n]\n")
	return out.Bytes(), nil
}

// DecodeEclipses reads a file EncodeEclipses wrote.
func DecodeEclipses(file []byte) (*eclipses.Catalogue, error) {
	var all []eclipses.Eclipse
	if err := json.Unmarshal(file, &all); err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("%w: %w", packing.ErrFormat, errors.New("no eclipse"))
	}
	for _, e := range all {
		if e.Body < 0 || e.Body >= eclipses.Bodies || e.Kind < 0 || e.Kind >= eclipses.Kinds || !e.Date.Held() {
			return nil, fmt.Errorf("%w: an eclipse on %v", packing.ErrFormat, e.Date)
		}
	}
	return eclipses.New(all), nil
}
