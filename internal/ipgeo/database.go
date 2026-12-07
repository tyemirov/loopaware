package ipgeo

import (
	"fmt"
	"net/netip"
	"os"
	"strings"

	"github.com/oschwald/maxminddb-golang/v2"
)

const (
	// DatabaseType identifies LoopAware's country and region snapshot.
	DatabaseType = "DBIP-Country-Region"
	// AttributionURL identifies the source of the IP estimates.
	AttributionURL       = "https://db-ip.com"
	undefinedCountryCode = "ZZ"
)

// Exclude shared, special-use, documentation, and reserved ranges that
// netip.Addr.IsGlobalUnicast still classifies as unicast.
var nonPublicPrefixes = [...]netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:2::/48"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("3fff::/20"),
}

var ipv6GlobalUnicast = netip.MustParsePrefix("2000::/3")

// Area identifies the country and optional first administrative subdivision of a public IP.
type Area struct {
	CountryCode string
	CountryName string
	Region      string
}

// Database reads one immutable, local geolocation snapshot.
type Database struct {
	records *maxminddb.Reader
}

// Open loads and verifies the configured snapshot before it can serve lookups.
func Open(path string) (*Database, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read IP geolocation database %q: %w", path, err)
	}
	records, err := maxminddb.OpenBytes(contents)
	if err != nil {
		return nil, fmt.Errorf("open IP geolocation database %q: %w", path, err)
	}
	if records.Metadata.DatabaseType != DatabaseType || records.Metadata.IPVersion != 6 {
		return nil, fmt.Errorf("open IP geolocation database %q: expected an IPv4 and IPv6 %s snapshot", path, DatabaseType)
	}
	if err := records.Verify(); err != nil {
		return nil, fmt.Errorf("verify IP geolocation database %q: %w", path, err)
	}
	return &Database{records: records}, nil
}

// Lookup returns an area for a public IPv4 or IPv6 address covered by the snapshot.
func (database *Database) Lookup(rawAddress string) (Area, bool, error) {
	address, err := netip.ParseAddr(strings.TrimSpace(rawAddress))
	if err != nil || !isPublic(address.Unmap()) {
		return Area{}, false, nil
	}
	result := database.records.Lookup(address.Unmap())
	if err := result.Err(); err != nil {
		return Area{}, false, fmt.Errorf("look up public IP geolocation: %w", err)
	}
	if !result.Found() {
		return Area{}, false, nil
	}
	var record struct {
		Country struct {
			Code  string `maxminddb:"iso_code"`
			Names names  `maxminddb:"names"`
		} `maxminddb:"country"`
		Subdivisions []struct {
			Names names `maxminddb:"names"`
		} `maxminddb:"subdivisions"`
	}
	if err := result.Decode(&record); err != nil {
		return Area{}, false, fmt.Errorf("decode public IP geolocation: %w", err)
	}
	if record.Country.Code == undefinedCountryCode {
		return Area{}, false, nil
	}
	area := Area{
		CountryCode: record.Country.Code,
		CountryName: strings.TrimSpace(record.Country.Names.English),
	}
	if len(record.Subdivisions) != 0 {
		area.Region = strings.TrimSpace(record.Subdivisions[0].Names.English)
	}
	if len(area.CountryCode) != 2 || area.CountryCode[0] < 'A' || area.CountryCode[0] > 'Z' || area.CountryCode[1] < 'A' || area.CountryCode[1] > 'Z' || area.CountryName == "" {
		return Area{}, false, fmt.Errorf("decode public IP geolocation: invalid country record")
	}
	return area, true, nil
}

type names struct {
	English string `maxminddb:"en"`
}

func isPublic(address netip.Addr) bool {
	if !address.IsGlobalUnicast() || address.IsPrivate() || address.Zone() != "" || (address.Is6() && !ipv6GlobalUnicast.Contains(address)) {
		return false
	}
	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}
