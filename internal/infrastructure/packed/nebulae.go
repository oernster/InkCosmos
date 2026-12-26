package packed

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"

	"inkcosmos/internal/domain/nebulae"
)

// NebulaeFile is the list of the nebulae; their pictures are in the folder
// beside it, two to each: the whole one and the one the gallery shows.
const (
	NebulaeFile = "nebulae.json"
	pictures    = "nebulae"
	wholeEnds   = ".jpg"
	smallEnds   = "-small.jpg"
)

// Pictured is a nebula with its pictures, both JPEGs.
type Pictured struct {
	nebulae.Nebula
	Whole, Small []byte
}

// Picture is the picture built in of the nebula of a key.
func Picture(key string, small bool) (image.Image, error) {
	ends := wholeEnds
	if small {
		ends = smallEnds
	}
	raw, err := files.ReadFile(path.Join(folder, pictures, key+ends))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}

// WriteNebulae writes the nebulae and their pictures into the folder data.
// Whatever pictures were there are taken away first, so that none outlives its
// nebula.
func WriteNebulae(data string, all []Pictured) error {
	list := make([]nebulae.Nebula, len(all))
	for i, n := range all {
		list[i] = n.Nebula
	}
	raw, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	const readable, open = 0o644, 0o755
	in := filepath.Join(data, pictures)
	if err := errors.Join(os.RemoveAll(in), os.MkdirAll(in, open)); err != nil {
		return err
	}
	for _, n := range all {
		if err := errors.Join(os.WriteFile(filepath.Join(in, n.Key+wholeEnds), n.Whole, readable), os.WriteFile(filepath.Join(in, n.Key+smallEnds), n.Small, readable)); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(data, NebulaeFile), append(raw, '\n'), readable)
}

func decodeNebulae(raw []byte) (*nebulae.Atlas, error) {
	var all []nebulae.Nebula
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, errors.New("no nebula")
	}
	return nebulae.New(all), nil
}
