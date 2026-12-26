package main

import (
	"context"
	"fmt"

	"remarkablepro-common/infrastructure/pinned"

	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/infrastructure/sources"
)

// GeoNames' tables of cities, regions and countries as they were on 25 December
// 2026. It serves those of today only.
var geonames = []pinned.Source{
	{Name: "cities5000.zip", Address: "https://download.geonames.org/export/dump/cities5000.zip", Sum: "3369a51aca8835f4753562d13c800d4e44b962a5742dc7c5ae2118988bf348c7"},
	{Name: "admin1.txt", Address: "https://download.geonames.org/export/dump/admin1CodesASCII.txt", Sum: "f8f097f17c62ce2d751a235be3cae5ca5d099c5794d8eab3afb0385f08f05813"},
	{Name: "countryInfo.txt", Address: "https://download.geonames.org/export/dump/countryInfo.txt", Sum: "79f8f59ea01cbb40438bf1856dd6c2ff201f03f8fc72d0530b2646aaf603ef04"},
}

// gazetteer makes the cities (FR-160).
func gazetteer(ctx context.Context, from string, newer bool) error {
	files := make([][]byte, len(geonames))
	for i, s := range geonames {
		var err error
		if files[i], err = newest(ctx, s, from, newer); err != nil {
			return err
		}
	}
	all, err := sources.ReadCities(files[0], files[1], files[2])
	if err != nil {
		return err
	}
	fmt.Println(len(all), "cities")
	raw, err := packed.EncodeCities(all)
	if err != nil {
		return err
	}
	return write(packed.CitiesFile, raw)
}
