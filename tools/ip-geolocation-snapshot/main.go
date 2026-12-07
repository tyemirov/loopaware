// The ip-geolocation-snapshot command projects a DB-IP City Lite database to country and region.
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"

	"github.com/MarkoPoloResearchLab/loopaware/internal/ipgeo"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/maxminddb-golang/v2"
)

const (
	sourceDatabaseType  = "DBIP-City-Lite"
	snapshotDescription = "Country and region fields derived from DB-IP IP to City Lite (" + ipgeo.AttributionURL + "), licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)."
)

type englishName struct {
	English string `maxminddb:"en"`
}

type networkLocation struct {
	Country struct {
		Code  string      `maxminddb:"iso_code"`
		Names englishName `maxminddb:"names"`
	} `maxminddb:"country"`
	Subdivisions []struct {
		Names englishName `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
}

func main() {
	sourcePath := flag.String("source", "", "path to the decompressed DB-IP City Lite MMDB")
	outputPath := flag.String("output", "", "path to the derived MMDB")
	flag.Parse()
	if *sourcePath == "" || *outputPath == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := generateSnapshot(*sourcePath, *outputPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generateSnapshot(sourcePath, outputPath string) error {
	source, err := maxminddb.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("open source database %q: %w", sourcePath, err)
	}
	defer source.Close()

	output, err := os.CreateTemp(filepath.Dir(outputPath), ".geolocation-*.mmdb")
	if err != nil {
		return fmt.Errorf("create snapshot next to %q: %w", outputPath, err)
	}
	defer os.Remove(output.Name())
	buildErr := buildSnapshot(source, output)
	closeErr := output.Close()
	if buildErr != nil {
		return fmt.Errorf("generate snapshot from %q: %w", sourcePath, buildErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close snapshot for %q: %w", outputPath, closeErr)
	}
	if err := os.Rename(output.Name(), outputPath); err != nil {
		return fmt.Errorf("replace snapshot %q: %w", outputPath, err)
	}
	return nil
}

func buildSnapshot(source *maxminddb.Reader, output io.Writer) error {
	if source.Metadata.DatabaseType != sourceDatabaseType {
		return fmt.Errorf("database type %q, expected %s", source.Metadata.DatabaseType, sourceDatabaseType)
	}
	if source.Metadata.BuildEpoch == 0 || source.Metadata.IPVersion != 6 {
		return fmt.Errorf("source requires a build timestamp and IPv4 and IPv6 coverage")
	}

	tree, err := mmdbwriter.New(mmdbwriter.Options{
		BuildEpoch:              source.Metadata.BuildTime().Unix(),
		DatabaseType:            ipgeo.DatabaseType,
		Description:             map[string]string{"en": snapshotDescription},
		DisableIPv4Aliasing:     true,
		IncludeReservedNetworks: true,
		IPVersion:               6,
		Languages:               []string{"en"},
		RecordSize:              24,
	})
	if err != nil {
		return fmt.Errorf("initialize snapshot tree: %w", err)
	}
	var networkCount int
	for result := range source.Networks() {
		var location networkLocation
		if err := result.Decode(&location); err != nil {
			return fmt.Errorf("read source prefix %s: %w", result.Prefix(), err)
		}
		if location.Country.Code == "" {
			continue
		}
		record := mmdbtype.Map{
			"country": mmdbtype.Map{
				"iso_code": mmdbtype.String(location.Country.Code),
				"names":    mmdbtype.Map{"en": mmdbtype.String(location.Country.Names.English)},
			},
		}
		if len(location.Subdivisions) > 0 && location.Subdivisions[0].Names.English != "" {
			record["subdivisions"] = mmdbtype.Slice{
				mmdbtype.Map{"names": mmdbtype.Map{"en": mmdbtype.String(location.Subdivisions[0].Names.English)}},
			}
		}
		prefix := result.Prefix()
		network := &net.IPNet{IP: prefix.Addr().AsSlice(), Mask: net.CIDRMask(prefix.Bits(), prefix.Addr().BitLen())}
		if err := tree.Insert(network, record); err != nil {
			return fmt.Errorf("write snapshot prefix %s: %w", prefix, err)
		}
		networkCount++
	}
	if networkCount == 0 {
		return fmt.Errorf("source has no networks with country records")
	}
	if _, err := tree.WriteTo(output); err != nil {
		return fmt.Errorf("serialize snapshot: %w", err)
	}
	return nil
}
