# Website

The landing page for `unicli.varun.win` is plain HTML and CSS in `site/`:

- `site/index.html` — landing page
- `site/download.html` — Windows, Linux, and macOS build instructions
- `site/site.css` — shared responsive styling

`npm run build` copies these files and the registry JSON into the ignored
`dist/` directory. Cloudflare Workers allows one static assets directory, so
the same Hono Worker serves the website on `unicli.varun.win` and the registry
API on `registry.unicli.varun.win`. Hono only maps routes to asset files; page
markup is edited directly in HTML.

Run `npm run dev` to preview locally and `npm test` to check routes and assets.
`npm run deploy` rebuilds the assets and publishes the Worker. Both hostnames
must be attached to that Worker in Cloudflare.

No prebuilt UniCLI binaries are published yet. The download page says so and
provides source build commands for each operating system.
