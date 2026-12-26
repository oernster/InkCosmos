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
	"strings"

	"inkcosmos/internal/domain/gallery"
)

// Album is a gallery as it is kept: File lists its photographs of Sorts, whose
// pictures are in a folder beside it, two to each: the whole one and the one the
// gallery shows.
type Album struct {
	File   string
	Sorts  []gallery.Sort
	folder string
}

// The albums there are. A key without a folder is a nebula's.
var (
	Nebulae  = Album{"nebulae.json", gallery.Nebulae, "nebulae"}
	Galaxies = Album{"galaxies.json", gallery.Galaxies, "galaxies"}
	Centres  = Album{"centres.json", gallery.Centres, "centres"}
)

const (
	wholeEnds = ".jpg"
	smallEnds = "-small.jpg"
)

// Pictured is a photograph with its pictures, both JPEGs.
type Pictured struct {
	gallery.Photograph
	Whole, Small []byte
}

// Key is what the pictures of one called name, in plain letters, are kept under.
func (a Album) Key(name string) string {
	if a.folder == Nebulae.folder {
		return name
	}
	return path.Join(a.folder, name)
}

// keptAt is where the pictures of a key are kept in the folder data.
func keptAt(key string) string {
	if !strings.Contains(key, "/") {
		return path.Join(Nebulae.folder, key)
	}
	return key
}

// Picture is the picture built in under a key.
func Picture(key string, small bool) (image.Image, error) {
	ends := wholeEnds
	if small {
		ends = smallEnds
	}
	raw, err := files.ReadFile(path.Join(folder, keptAt(key)+ends))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}

// Write writes the photographs of an album and their pictures into the folder
// data. Whatever pictures were there are taken away first, so that none outlives
// its photograph.
func (a Album) Write(data string, all []Pictured) error {
	list := make([]gallery.Photograph, len(all))
	for i, p := range all {
		list[i] = p.Photograph
	}
	raw, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	const readable, open = 0o644, 0o755
	in := filepath.Join(data, a.folder)
	if err := errors.Join(os.RemoveAll(in), os.MkdirAll(in, open)); err != nil {
		return err
	}
	for _, p := range all {
		at := filepath.Join(data, filepath.FromSlash(keptAt(p.Key)))
		if err := errors.Join(os.WriteFile(at+wholeEnds, p.Whole, readable), os.WriteFile(at+smallEnds, p.Small, readable)); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(data, a.File), append(raw, '\n'), readable)
}

func (a Album) decode(raw []byte) (*gallery.Atlas, error) {
	var all []gallery.Photograph
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, errors.New("no photograph")
	}
	return gallery.New(a.Sorts, all)
}
