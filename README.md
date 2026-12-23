# AI Stack for SAIL

AI Stack for SAIL is the community home for SAIL infrastructure, training,
inference, blueprints, and operational guidance. The documentation
website is the primary entry point for the project.

## Repository layout

- [`website/`](website/) contains the English Docusaurus website and its
  deployment configuration.
- [`infra/`](infra/) contains `sail-infra-stack`, the secondary Go tool that
  packages and validates the SAIL Infra Stack deployment bundle.

The repository also indexes related flytiger-eco projects and selected
external ecosystem projects without pulling their source code into this
repository.

## Documentation

The published website is available at:

<https://flytiger-eco.github.io/ai-stack-for-sail/>

To run the website locally:

```sh
cd website
npm ci
npm run start
```

To create a production build:

```sh
cd website
npm ci
npm run build
```

## SAIL Infra Stack tool

The `sail-infra-stack` CLI is maintained as an independent Go module under
`infra/`:

```sh
cd infra
go run ./cmd/sail-infra-stack --help
```

See the [Infra Stack README](infra/README.md) for the manifest format, bundle
build commands, deployment output, smoke checks, and Go tests.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
