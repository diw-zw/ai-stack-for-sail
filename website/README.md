# AI Stack for SAIL website

This directory contains the primary documentation website for AI Stack for
SAIL. The site uses Docusaurus and is published to GitHub Pages.

## Local development

Use Node.js 22 or later:

```sh
npm ci
npm run start
```

Create a production build with:

```sh
npm ci
npm run build
```

The build treats broken document links as errors.

## Content organization

- `docs/infra/`: platform components and infrastructure capabilities.
- `docs/blueprints/`: scenario-oriented deployment patterns.
- `docs/guidance/`: operational and performance guidance.
- `src/pages/`: the website landing page.
- `static/`: public static assets.

Each sidebar is generated from its corresponding documentation directory.
Use `_category_.json` for category labels and ordering, and keep category
landing pages in `index.md`.

Pages marked **Planned** describe documentation scope only. They must not
claim that an implementation or validation already exists.

## Language policy

English is the default and only published language in phase one. Chinese
content is a phase-two work item and should not be added to the site until the
English information architecture is stable.
