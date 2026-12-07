package main

import (
	"bytes"
	"net"
	"net/netip"
	"testing"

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
	require.Equal(t, "DBIP-Country-Region", result.Metadata.DatabaseType)
	require.Equal(t, reader.Metadata.BuildEpoch, result.Metadata.BuildEpoch)

	for _, test := range []struct {
		address     string
		countryCode string
		countryName string
		regionName  string
	}{
		{address: "8.8.8.8", countryCode: "US", countryName: "United States", regionName: "California"},
		{address: "::ffff:8.8.8.8", countryCode: "US", countryName: "United States", regionName: "California"},
		{address: "2606:4700::11", countryCode: "CA", countryName: "Canada"},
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
			var value map[string]any
			require.NoError(t, lookup.Decode(&value))
			require.Equal(t, expected, value)
		})
	}
	require.False(t, result.Lookup(netip.MustParseAddr("1.1.1.1")).Found())
}
