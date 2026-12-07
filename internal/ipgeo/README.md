# Subdivision reference

`subdivision_data.go` contains current subdivision codes, English labels, and their first-level subdivisions from Unicode CLDR 49, pinned at `96e54b273d2da4ec6fbad350ba19ff23fa24a588`. The resolver matches subdivision codes and normalized labels within one country. It retains the country when a label is unknown or matches more than one first-level subdivision. [English labels](https://github.com/unicode-org/cldr/blob/96e54b273d2da4ec6fbad350ba19ff23fa24a588/common/subdivisions/en.xml) · [Containment](https://github.com/unicode-org/cldr/blob/96e54b273d2da4ec6fbad350ba19ff23fa24a588/common/supplemental/subdivisions.xml)

The CLDR data is copyright Unicode, Inc. and uses Unicode License V3. [License notice](LICENSE.unicode) · [Upstream license](https://github.com/unicode-org/cldr/blob/96e54b273d2da4ec6fbad350ba19ff23fa24a588/LICENSE)

The resolver uses the pinned `golang.org/x/text` package to canonicalize country aliases before selecting country codes, country names, and subdivisions. For example, `UK` resolves to `GB` (United Kingdom).

## DB-IP subdivision names

The resolver recognizes these additional names from the bundled December 2026 DB-IP snapshot. Each mapping applies only within its country. [Snapshot provenance](../../configs/geoip/README.md)

| Country code | DB-IP subdivision name | Observed lookup address | Canonical subdivision |
| --- | --- | --- | --- |
| `DE` | State of Berlin | `193.175.54.36` | `DE-BE` Berlin |
| `US` | District of Columbia | `140.147.249.7` | `US-DC` Washington DC |

The same snapshot returns the canonical Berlin label for `160.45.20.1`.

## Regenerate the table

Save the two pinned source files as `en.xml` and `subdivisions.xml`. Verify these SHA-256 digests before running the generator.

```text
637705773cb923d63bf71abaf05e6246fd853ef98f143bd9796b11d2c5ac10c0  en.xml
63095a3b5bd4e0a00d9e1cf96853808cacd0ec7c826dbcbfd31755c6cb9b6c55  subdivisions.xml
```

From the repository root, set `cldr_directory` to the directory that contains both files. Generate the table and compare it with the tracked artifact.

```bash
GOWORK=off go run ./internal/ipgeo/generate_subdivisions.go \
  "$cldr_directory/en.xml" "$cldr_directory/subdivisions.xml" > "$cldr_directory/subdivision_data.go" &&
  cmp "$cldr_directory/subdivision_data.go" internal/ipgeo/subdivision_data.go
```
