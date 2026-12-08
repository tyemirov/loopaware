package ipgeo

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strings"

	"github.com/oschwald/maxminddb-golang/v2"
)

const (
	// DatabaseType identifies LoopAware's country, region, and city snapshot.
	DatabaseType = "DBIP-City"
	// AttributionURL identifies the source of the IP estimates.
	AttributionURL       = "https://db-ip.com"
	undefinedCountryCode = "ZZ"
	// maximumSnapshotSize bounds the allocation that the gzip trailer requests.
	maximumSnapshotSize = 512 << 20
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

// Area identifies the country, optional first administrative subdivision, and optional city of a public IP.
// A nonempty City always comes with the city's Latitude and Longitude.
type Area struct {
	CountryCode string
	CountryName string
	Region      string
	City        string
	Latitude    float64
	Longitude   float64
}

// Database reads one immutable, local geolocation snapshot.
type Database struct {
	records *maxminddb.Reader
}

// Open loads, decompresses, and verifies the configured gzip snapshot before it can serve lookups.
func Open(path string) (*Database, error) {
	contents, err := decompress(path)
	if err != nil {
		return nil, err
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

// decompress reads a single-member gzip file into one buffer sized from the gzip trailer,
// so the snapshot occupies only its own size in memory.
func decompress(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read IP geolocation database %q: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("read IP geolocation database %q: %w", path, err)
	}
	decompressor, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("decompress IP geolocation database %q: %w", path, err)
	}
	decompressor.Multistream(false)
	var trailer [4]byte
	if _, err := file.ReadAt(trailer[:], info.Size()-int64(len(trailer))); err != nil {
		return nil, fmt.Errorf("decompress IP geolocation database %q: %w", path, err)
	}
	size := binary.LittleEndian.Uint32(trailer[:])
	if size > maximumSnapshotSize {
		return nil, fmt.Errorf("decompress IP geolocation database %q: the gzip trailer claims %d bytes, above the %d-byte limit", path, size, maximumSnapshotSize)
	}
	contents := make([]byte, size)
	if _, err := io.ReadFull(decompressor, contents); err != nil {
		return nil, fmt.Errorf("decompress IP geolocation database %q: %w", path, err)
	}
	// A clean end of stream confirms the gzip checksum and that the trailer size was exact.
	if extra, err := decompressor.Read(trailer[:1]); extra != 0 || err != io.EOF {
		return nil, fmt.Errorf("decompress IP geolocation database %q: the gzip trailer does not match the snapshot size", path)
	}
	return contents, nil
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
		City struct {
			Names names `maxminddb:"names"`
		} `maxminddb:"city"`
		Location *struct {
			Latitude  float64 `maxminddb:"latitude"`
			Longitude float64 `maxminddb:"longitude"`
		} `maxminddb:"location"`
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
	city := strings.TrimSpace(record.City.Names.English)
	if (city == "") != (record.Location == nil) {
		return Area{}, false, fmt.Errorf("decode public IP geolocation: a city requires its coordinates")
	}
	if city != "" {
		// The positive range test also rejects NaN.
		latitude, longitude := record.Location.Latitude, record.Location.Longitude
		if !(latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180) {
			return Area{}, false, fmt.Errorf("decode public IP geolocation: invalid city coordinates")
		}
		area.City, area.Latitude, area.Longitude = city, record.Location.Latitude, record.Location.Longitude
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
