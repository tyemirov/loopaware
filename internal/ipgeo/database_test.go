package ipgeo_test

import (
	"compress/gzip"
	"math"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/stretchr/testify/require"
)

type snapshotNetwork struct {
	prefix string
	record mmdbtype.Map
}

func countryRecord(code, name string) mmdbtype.Map {
	return mmdbtype.Map{"iso_code": mmdbtype.String(code), "names": mmdbtype.Map{"en": mmdbtype.String(name)}}
}

func englishNames(name string) mmdbtype.Map {
	return mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(name)}}
}

func writeSnapshot(t *testing.T, databaseType string, networks []snapshotNetwork) string {
	t.Helper()
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: databaseType, IPVersion: 6, IncludeReservedNetworks: true,
		Description: map[string]string{"en": "LoopAware unit test geolocation"},
	})
	require.NoError(t, err)
	for _, network := range networks {
		_, parsed, parseErr := net.ParseCIDR(network.prefix)
		require.NoError(t, parseErr)
		require.NoError(t, writer.Insert(parsed, network.record))
	}
	path := filepath.Join(t.TempDir(), "snapshot.mmdb.gz")
	file, err := os.Create(path)
	require.NoError(t, err)
	compressed := gzip.NewWriter(file)
	_, err = writer.WriteTo(compressed)
	require.NoError(t, err)
	require.NoError(t, compressed.Close())
	require.NoError(t, file.Close())
	return path
}

func TestLookupReturnsCityEstimates(t *testing.T) {
	database, err := ipgeo.Open(writeSnapshot(t, ipgeo.DatabaseType, []snapshotNetwork{
		{prefix: "8.8.8.0/24", record: mmdbtype.Map{
			"country":      countryRecord("US", "United States"),
			"subdivisions": mmdbtype.Slice{englishNames("California")},
			"city":         englishNames("Mountain View"),
			"location":     mmdbtype.Map{"latitude": mmdbtype.Float64(37.422), "longitude": mmdbtype.Float64(-122.085)},
		}},
		{prefix: "2606:4700::/32", record: mmdbtype.Map{"country": countryRecord("CA", "Canada")}},
		{prefix: "9.9.9.0/24", record: mmdbtype.Map{"country": countryRecord("ZZ", "Undefined")}},
		{prefix: "100.64.0.0/10", record: mmdbtype.Map{"country": countryRecord("US", "United States")}},
	}))
	require.NoError(t, err)

	tests := []struct {
		name    string
		address string
		want    ipgeo.Area
		found   bool
	}{
		{name: "city and coordinates", address: "8.8.8.8", found: true, want: ipgeo.Area{
			CountryCode: "US", CountryName: "United States", Region: "California",
			City: "Mountain View", Latitude: 37.422, Longitude: -122.085,
		}},
		{name: "IPv4-mapped IPv6 address", address: "::ffff:8.8.8.8", found: true, want: ipgeo.Area{
			CountryCode: "US", CountryName: "United States", Region: "California",
			City: "Mountain View", Latitude: 37.422, Longitude: -122.085,
		}},
		{name: "country without a city", address: "2606:4700::1", found: true, want: ipgeo.Area{CountryCode: "CA", CountryName: "Canada"}},
		{name: "undefined country", address: "9.9.9.9"},
		{name: "shared address space", address: "100.64.0.1"},
		{name: "private address", address: "192.168.1.1"},
		{name: "invalid address", address: "not-an-address"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			area, found, lookupErr := database.Lookup(test.address)
			require.NoError(t, lookupErr)
			require.Equal(t, test.found, found)
			require.Equal(t, test.want, area)
		})
	}
}

func cityRecord(latitude, longitude float64) mmdbtype.Map {
	return mmdbtype.Map{
		"country":  countryRecord("US", "United States"),
		"city":     englishNames("Nowhere"),
		"location": mmdbtype.Map{"latitude": mmdbtype.Float64(latitude), "longitude": mmdbtype.Float64(longitude)},
	}
}

func TestLookupRejectsInvalidCityRecords(t *testing.T) {
	database, err := ipgeo.Open(writeSnapshot(t, ipgeo.DatabaseType, []snapshotNetwork{
		{prefix: "8.8.8.0/24", record: mmdbtype.Map{"country": countryRecord("US", "United States"), "city": englishNames("Mountain View")}},
		{prefix: "1.1.1.0/24", record: mmdbtype.Map{
			"country":  countryRecord("AU", "Australia"),
			"location": mmdbtype.Map{"latitude": mmdbtype.Float64(-33.86), "longitude": mmdbtype.Float64(151.2)},
		}},
		{prefix: "4.4.4.0/24", record: cityRecord(91, 0)},
		{prefix: "4.4.5.0/24", record: cityRecord(0, 181)},
		{prefix: "4.4.6.0/24", record: cityRecord(math.NaN(), 0)},
		{prefix: "4.4.7.0/24", record: cityRecord(0, math.NaN())},
	}))
	require.NoError(t, err)
	for _, address := range []string{"8.8.8.8", "1.1.1.1", "4.4.4.4", "4.4.5.4", "4.4.6.4", "4.4.7.4"} {
		_, found, lookupErr := database.Lookup(address)
		require.ErrorContains(t, lookupErr, "decode public IP geolocation", address)
		require.False(t, found, address)
	}
}

func TestOpenRequiresTheCitySnapshot(t *testing.T) {
	_, err := ipgeo.Open(writeSnapshot(t, "DBIP-Country-Region", []snapshotNetwork{
		{prefix: "8.8.8.0/24", record: mmdbtype.Map{"country": countryRecord("US", "United States")}},
	}))
	require.ErrorContains(t, err, ipgeo.DatabaseType)

	uncompressed, err := os.Create(filepath.Join(t.TempDir(), "snapshot.mmdb"))
	require.NoError(t, err)
	_, err = uncompressed.WriteString("not a gzip stream")
	require.NoError(t, err)
	require.NoError(t, uncompressed.Close())
	_, err = ipgeo.Open(uncompressed.Name())
	require.ErrorContains(t, err, "decompress IP geolocation database")

	snapshotPath := writeSnapshot(t, ipgeo.DatabaseType, []snapshotNetwork{
		{prefix: "8.8.8.0/24", record: mmdbtype.Map{"country": countryRecord("US", "United States")}},
	})
	compressed, err := os.ReadFile(snapshotPath)
	require.NoError(t, err)
	for _, test := range []struct {
		name  string
		bytes []byte
	}{
		{name: "truncated", bytes: compressed[:len(compressed)/2]},
		{name: "understated size", bytes: append(append([]byte{}, compressed[:len(compressed)-4]...), 1, 0, 0, 0)},
		{name: "overstated size", bytes: append(append([]byte{}, compressed[:len(compressed)-4]...), 0, 0, 0, 16)},
		{name: "size above limit", bytes: append(append([]byte{}, compressed[:len(compressed)-4]...), 255, 255, 255, 255)},
	} {
		t.Run(test.name, func(t *testing.T) {
			damaged, createErr := os.Create(filepath.Join(t.TempDir(), "snapshot.mmdb.gz"))
			require.NoError(t, createErr)
			_, createErr = damaged.Write(test.bytes)
			require.NoError(t, createErr)
			require.NoError(t, damaged.Close())
			_, openErr := ipgeo.Open(damaged.Name())
			require.ErrorContains(t, openErr, "decompress IP geolocation database")
		})
	}
}
