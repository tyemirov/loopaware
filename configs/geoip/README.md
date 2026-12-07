# IP geolocation snapshot

`dbip-country-region.mmdb` is derived from the December 2026 DB-IP IP to City Lite release. It keeps the country code, English country name, and English name of the first subdivision when available. It covers IPv4 and IPv6. The snapshot carries DB-IP attribution and identifies the changes in its metadata. [IP geolocation by DB-IP](https://db-ip.com/db/download/ip-to-city-lite) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

| Artifact | Digest |
| --- | --- |
| December 2026 source archive | SHA-256 `9d04994aff5295a26485012de9ef78510b62d2855f23b770f6934235afc12ae4` |
| Source MMDB | Publisher SHA-1 `a7403d07372b8165fa2012ad9fb8ef6aea0b4a1e` |
| Derived MMDB | SHA-256 `5f34c2f52975ec3166cdd1d350b553d1132321fdfb93493013f285632edbf9f1` |

## Refresh the snapshot

Download the published MMDB archive for the selected month and decompress it. Compare the decompressed file with the publisher's checksum before generating the snapshot. Run this command from the repository root with that file as the source.

```sh
go run ./tools/ip-geolocation-snapshot -source /path/to/dbip-city-lite.mmdb -output configs/geoip/dbip-country-region.mmdb
```

Record the source release and digests above, then run `make test-traffic-identity TRAFFIC_IDENTITY_PACKAGES=./tools/ip-geolocation-snapshot`. The generator preserves the source build timestamp and installs the completed file atomically. The next image build packages the new snapshot. Existing releases use the snapshot they shipped with.
