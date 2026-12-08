# IP geolocation snapshot

`dbip-city.mmdb.gz` is a gzip-compressed MMDB derived from the December 2026 DB-IP IP to City Lite release. It keeps the country code, English country name, and English name of the first subdivision when available. It keeps the English city name and city coordinates only when the source network has both. It covers IPv4 and IPv6. The snapshot carries DB-IP attribution and identifies the changes in its metadata. [IP geolocation by DB-IP](https://db-ip.com/db/download/ip-to-city-lite) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

| Artifact | Digest |
| --- | --- |
| December 2026 source archive | SHA-256 `9d04994aff5295a26485012de9ef78510b62d2855f23b770f6934235afc12ae4` |
| Source MMDB | Publisher SHA-1 `a7403d07372b8165fa2012ad9fb8ef6aea0b4a1e` |
| Derived MMDB, decompressed | SHA-256 `948da4128189bc7c3df40ec8d4245eb2a3a312f71cfbdfea97ac9239f30dab5f` |
| Derived gzip file | SHA-256 `a5ab7f382f948a0ffeb61053d7bf67a48339d24544cf694b98cb1b9821f8e431` |

The decompressed MMDB digest is the reproducible identity of the snapshot. The generator writes the gzip header without a file name or modification time, but a different Go compressor version can produce different gzip bytes for the same MMDB.

## Refresh the snapshot

Download the published MMDB archive for the selected month and decompress it. Compare the decompressed file with the publisher's checksum before generating the snapshot. Run this command from the repository root with that file as the source.

```sh
go run ./tools/ip-geolocation-snapshot -source /path/to/dbip-city-lite.mmdb -output configs/geoip/dbip-city.mmdb.gz
```

Record the source release and digests above, then run `make test-traffic-identity TRAFFIC_IDENTITY_PACKAGES=./tools/ip-geolocation-snapshot`. The generator preserves the source build timestamp and installs the completed file atomically. The next image build packages the new snapshot. Existing releases use the snapshot they shipped with.

Each refresh adds about 57 MiB to the repository history because Git cannot store compressed snapshots as deltas. Refresh the snapshot only when a release needs newer IP data, not on every monthly DB-IP release.
