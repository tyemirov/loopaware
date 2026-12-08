package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"math"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/maxminddb-golang/v2"
	"github.com/stretchr/testify/require"
)

func TestTrafficIdentityGeolocationSnapshot(t *testing.T) {
	source, err := mmdbwriter.New(mmdbwriter.Options{
		BuildEpoch:   1796083200,
		DatabaseType: "DBIP-City-Lite",
		IPVersion:    6,
	})
	require.NoError(t, err)
	addNetwork := func(prefix string, record mmdbtype.Map) {
		t.Helper()
		_, network, parseErr := net.ParseCIDR(prefix)
		require.NoError(t, parseErr)
		require.NoError(t, source.Insert(network, record))
	}
	addNetwork("8.8.8.0/24", mmdbtype.Map{
		"country": mmdbtype.Map{
			"iso_code": mmdbtype.String("US"),
			"names": mmdbtype.Map{
				"en": mmdbtype.String("United States"),
				"fr": mmdbtype.String("États-Unis"),
			},
		},
		"subdivisions": mmdbtype.Slice{
			mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("California")}},
			mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("Santa Clara County")}},
		},
		"city":     mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("Mountain View")}},
		"location": mmdbtype.Map{"latitude": mmdbtype.Float64(37.4), "longitude": mmdbtype.Float64(-122.1)},
	})
	addNetwork("2606:4700::/32", mmdbtype.Map{
		"country": mmdbtype.Map{"iso_code": mmdbtype.String("CA"), "names": mmdbtype.Map{"en": mmdbtype.String("Canada")}},
	})
	addNetwork("2a02:908::/32", mmdbtype.Map{
		"country": mmdbtype.Map{"iso_code": mmdbtype.String("DE"), "names": mmdbtype.Map{"en": mmdbtype.String("Germany")}},
		"city":    mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("Frankfurt am Main")}},
	})
	addNetwork("49.36.0.0/16", mmdbtype.Map{
		"country":  mmdbtype.Map{"iso_code": mmdbtype.String("IN"), "names": mmdbtype.Map{"en": mmdbtype.String("India")}},
		"location": mmdbtype.Map{"latitude": mmdbtype.Float64(12.9141), "longitude": mmdbtype.Float64(74.856)},
	})
	addNetwork("2a00:1450::/32", mmdbtype.Map{
		"country":  mmdbtype.Map{"iso_code": mmdbtype.String("IE"), "names": mmdbtype.Map{"en": mmdbtype.String("Ireland")}},
		"city":     mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("  ")}},
		"location": mmdbtype.Map{"latitude": mmdbtype.Float64(53.3), "longitude": mmdbtype.Float64(-6.2)},
	})
	addNetwork("1.1.1.0/24", mmdbtype.Map{
		"city": mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("Sydney")}},
	})
	var raw bytes.Buffer
	_, err = source.WriteTo(&raw)
	require.NoError(t, err)
	reader, err := maxminddb.OpenBytes(raw.Bytes())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })

	var snapshot bytes.Buffer
	require.NoError(t, buildSnapshot(reader, &snapshot))
	var repeat bytes.Buffer
	require.NoError(t, buildSnapshot(reader, &repeat))
	require.Equal(t, snapshot.Bytes(), repeat.Bytes())
	result, err := maxminddb.OpenBytes(snapshot.Bytes())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, result.Close()) })
	require.NoError(t, result.Verify())
	require.Equal(t, "DBIP-City", result.Metadata.DatabaseType)
	require.Equal(t, reader.Metadata.BuildEpoch, result.Metadata.BuildEpoch)

	for _, test := range []struct {
		address     string
		countryCode string
		countryName string
		regionName  string
		cityName    string
		latitude    float64
		longitude   float64
	}{
		{address: "8.8.8.8", countryCode: "US", countryName: "United States", regionName: "California", cityName: "Mountain View", latitude: 37.4, longitude: -122.1},
		{address: "::ffff:8.8.8.8", countryCode: "US", countryName: "United States", regionName: "California", cityName: "Mountain View", latitude: 37.4, longitude: -122.1},
		{address: "2606:4700::11", countryCode: "CA", countryName: "Canada"},
		{address: "2a02:908::1", countryCode: "DE", countryName: "Germany"},
		{address: "49.36.0.1", countryCode: "IN", countryName: "India"},
		{address: "2a00:1450::1", countryCode: "IE", countryName: "Ireland"},
	} {
		t.Run(test.address, func(t *testing.T) {
			lookup := result.Lookup(netip.MustParseAddr(test.address).Unmap())
			require.True(t, lookup.Found())
			expected := map[string]any{
				"country": map[string]any{"iso_code": test.countryCode, "names": map[string]any{"en": test.countryName}},
			}
			if test.regionName != "" {
				expected["subdivisions"] = []any{map[string]any{"names": map[string]any{"en": test.regionName}}}
			}
			if test.cityName != "" {
				expected["city"] = map[string]any{"names": map[string]any{"en": test.cityName}}
				expected["location"] = map[string]any{"latitude": test.latitude, "longitude": test.longitude}
			}
			var value map[string]any
			require.NoError(t, lookup.Decode(&value))
			require.Equal(t, expected, value)
		})
	}
	require.False(t, result.Lookup(netip.MustParseAddr("1.1.1.1")).Found())

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "dbip-city-lite.mmdb")
	sourceFile, err := os.Create(sourcePath)
	require.NoError(t, err)
	_, err = sourceFile.Write(raw.Bytes())
	require.NoError(t, err)
	require.NoError(t, sourceFile.Close())
	outputPath := filepath.Join(directory, "dbip-city.mmdb.gz")
	require.NoError(t, generateSnapshot(sourcePath, outputPath))

	compressed, err := os.Open(outputPath)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, compressed.Close()) })
	decompressor, err := gzip.NewReader(compressed)
	require.NoError(t, err)
	require.True(t, decompressor.ModTime.IsZero())
	require.Empty(t, decompressor.Name)
	var generated bytes.Buffer
	_, err = generated.ReadFrom(decompressor)
	require.NoError(t, err)
	require.Equal(t, snapshot.Bytes(), generated.Bytes())

	for _, coordinates := range [][2]float64{{91, 0}, {0, -181}, {math.NaN(), 0}, {0, math.NaN()}} {
		invalid, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "DBIP-City-Lite", IPVersion: 6})
		require.NoError(t, err)
		_, invalidNetwork, err := net.ParseCIDR("8.8.4.0/24")
		require.NoError(t, err)
		require.NoError(t, invalid.Insert(invalidNetwork, mmdbtype.Map{
			"country":  mmdbtype.Map{"iso_code": mmdbtype.String("US"), "names": mmdbtype.Map{"en": mmdbtype.String("United States")}},
			"city":     mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String("Nowhere")}},
			"location": mmdbtype.Map{"latitude": mmdbtype.Float64(coordinates[0]), "longitude": mmdbtype.Float64(coordinates[1])},
		}))
		var invalidRaw bytes.Buffer
		_, err = invalid.WriteTo(&invalidRaw)
		require.NoError(t, err)
		invalidReader, err := maxminddb.OpenBytes(invalidRaw.Bytes())
		require.NoError(t, err)
		require.ErrorContains(t, buildSnapshot(invalidReader, io.Discard), "invalid city coordinates", coordinates)
	}

	database, err := ipgeo.Open(outputPath)
	require.NoError(t, err)
	area, found, err := database.Lookup("8.8.8.8")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, ipgeo.Area{CountryCode: "US", CountryName: "United States", Region: "California", City: "Mountain View", Latitude: 37.4, Longitude: -122.1}, area)
}
