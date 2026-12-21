# sail-infra-stack

`sail-infra-stack` builds the self-contained SAIL Infra Stack deployment
bundle. It is the infrastructure tool within the broader AI Stack for SAIL
project. Component chart versions, SHA-256 digests, deployment tiers, and
namespaces are pinned in `stack-manifest.yaml`.

## Manifest

The manifest uses `apiVersion: sail/v1alpha1` and `kind: StackManifest`. Every
component has the following fields:

```yaml
apiVersion: sail/v1alpha1
kind: StackManifest
components:
  - name: device-plugin-for-sail
    chartVersion: 0.3.2
    sha256: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
    tier: 1
    namespace: kube-system
constraints:
  kubernetes: ">=1.28"
  accelerator: ppu
```

Names and namespaces must be lowercase DNS labels, tiers start at 1, and the
digest must be exactly 64 hexadecimal characters. YAML decoding is strict, so
misspelled fields are rejected. Optional top-level `values` are rendered as the
bundle's `values/values.yaml`; without it, global name, image registry, and node
selector defaults are generated.

The checked-in manifest contains zero digests as placeholders because the
component charts are not published yet. Replace them with the actual artifact
digests before running `pack`.

## Build a bundle

Local charts use the filename `<component>-<chartVersion>.tgz`:

```sh
go run ./cmd/sail-infra-stack pack \
  --manifest stack-manifest.yaml \
  --charts-dir ./charts \
  --version v0.1.0 \
  --output dist/
```

An HTTP(S) source can be selected with `--chart-repo`; the same filename
convention is appended to that base URL:

```sh
go run ./cmd/sail-infra-stack pack --chart-repo https://charts.example.com/sail \
  --manifest stack-manifest.yaml --version v0.1.0 --output dist/
```

Every chart is read and its SHA-256 checked before the output is written. The
result is `dist/sail-infra-stack-v0.1.0.tgz` and contains:

```
stack.yaml
charts/*.tgz
values/values.yaml
deploy/helmfile.yaml
deploy/deploy.sh
```

`helmfile.yaml` orders releases with `needs` dependencies between tiers;
releases in one tier are independent and can run concurrently. The fallback
script explicitly starts each tier's Helm upgrades in the background and waits
for all of them before advancing:

```sh
tar -xzf dist/sail-infra-stack-v0.1.0.tgz -C /path/to/workdir
cd /path/to/workdir
helmfile -f deploy/helmfile.yaml apply
# or, without helmfile:
./deploy/deploy.sh
```

Chart fetching is abstracted by `source.ChartSource`; local-directory and HTTP
implementations are included. Real chart lint/template execution is deliberately
not run by this initial implementation because the component charts do not yet
exist.

## Smoke checks

The phase-one smoke command exposes the required post-deployment checks as
logging placeholders, so it is safe to run before the Kubernetes integrations
are implemented:

```sh
go run ./cmd/sail-infra-stack smoke
```

The placeholders cover device-plugin registration, PPU resource allocatability,
NPD Running state, and exporter metric scraping.

## Tests

```sh
go test ./...
go vet ./...
```
