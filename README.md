# JSON Remove Empty Strings UDF

This repository provides a ClickHouse executable UDF named `JSONRemoveEmptyStrings` that rewrites empty string values in a JSON string payload to `null` while preserving row order.

Rules
- Empty string values (`""`) are rewritten to JSON `null`.
- Nested objects/arrays are processed recursively.
- Duplicate keys and dotted key names are preserved as-is.
- Input/output format is `Raw` with one JSON string per row.
- The UDF exits with a descriptive error on malformed JSON input.
- Integer values outside the signed 64-bit range are converted to strings.

Repository layout
- `cmd/json_remove_empty_strings_udf/main.go`: Go UDF implementation.
- `udf/JSONRemoveEmptyStrings_function.xml`: ClickHouse executable UDF definition.
- `udf/udf_config.xml`: ClickHouse config to load executable UDF definitions.
- `scripts/build.sh`: CGO-disabled linux binaries for amd64/arm64.
- `scripts/integration_test.sh`: Docker Compose integration test.
- `testdata/`: input/expected fixtures and random samples.

Build
```sh
scripts/build.sh
```

Install (ClickHouse server)
1) Copy the binary to the ClickHouse user scripts directory:
```sh
sudo cp bin/json_remove_empty_strings_udf-linux-amd64 /var/lib/clickhouse/user_scripts/json_remove_empty_strings_udf
sudo chmod +x /var/lib/clickhouse/user_scripts/json_remove_empty_strings_udf
```
2) Copy the UDF definition file (name must end with `_function.xml`):
```sh
sudo cp udf/JSONRemoveEmptyStrings_function.xml /etc/clickhouse-server/user_defined/JSONRemoveEmptyStrings_function.xml
```
3) Ensure ClickHouse loads executable UDF configs:
```sh
sudo cp udf/udf_config.xml /etc/clickhouse-server/config.d/udf_config.xml
```
4) Restart ClickHouse:
```sh
sudo systemctl restart clickhouse-server
```

Integration test (Docker Compose)
```sh
scripts/integration_test.sh
```

Performance benchmark
```sh
go build -o bin/json_remove_empty_strings_udf ./cmd/json_remove_empty_strings_udf
scripts/bench_file.sh testdata/random.jsonl bin/json_remove_empty_strings_udf
```

Example
```sql
SELECT JSONRemoveEmptyStrings('{"a":null,"a":"x","b":""}');
```
Result:
```json
{"a":null,"a":"x","b":null}
```
