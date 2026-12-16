<img src="https://raw.githubusercontent.com/larakitdev/larakit/main/docs/images/icon.svg" alt="" width="64">

# Larakit demo

A full demo app built with [Larakit](https://github.com/larakitdev/larakit), admin panels for Laravel. It is a
coffee shop with a year of made-up data: orders, products, categories, brands, reviews, coupons, blog posts, customers
and the team, with a settings page and an order history for each customer. The login page fills in the demo account, so visitors only press "Sign in".

The demo account may do everything. To see the panel with fewer permissions, the login page also signs in as Tom,
an editor, or Marta, from support. What each role may do lives in the database: the Roles screen changes it, and the
Team screen gives people their roles. Nobody can change their own roles.

The palette button in the topbar tries the eight [theme presets](https://github.com/larakitdev/larakit/blob/main/docs/panel/themes-and-layout.md#presets).
The choice stays in your browser; a real panel picks its preset with `Theme.Preset`.

Try it online at **[demo.larakit.com](https://demo.larakit.com)**, or run it on your machine:

```bash
./demo-run.sh
```

It needs Go 1.27.4 or later. Then open <http://127.0.0.1:8765>. The demo account is `demo@larakit.dev` with the password `password`.

## Putting it online

Everyone shares one account and one database, so the demo protects itself:

- **It starts over.** Every hour, the data and the settings go back to how they started and uploaded photos are removed. The team
  stays, so nobody is signed out. `LARAKIT_DEMO_RESET` changes how often, such as `30m`; `0` never resets.
- **Tables have a ceiling.** A table takes only a few dozen rows more than it starts with. "New" goes away when it
  is full, and the forms that add a category, brand or customer from a select say so.
- **Writes are limited.** Each address may save, delete or run an action 30 times a minute and 300 times a day.
  Reading is never limited. Signing in allows five wrong passwords a minute.
- **Uploads are small.** A product photo is an image of 1 MB at most.
- **Nobody manages the team.** The Team screen only gives roles: the demo account can't add anyone, rename them or
  change a password. The roles go back to the three the demo starts with at every reset.

### With Docker

The [`Dockerfile`](Dockerfile) builds a small image that migrates and serves on port 8765. Give it two variables:

```bash
APP_KEY=base64:...            # openssl rand -base64 32
APP_URL=https://demo.example.com
```

Put it behind a proxy that handles HTTPS, such as the one in Dokploy, Coolify or Traefik. The image trusts the
forwarded address from private networks, so publish only the proxy, not port 8765. It needs no volume: the data
starts over anyway.

demo.larakit.com runs the image that [`.github/workflows/image.yml`](.github/workflows/image.yml) builds on every push
to `main`, `ghcr.io/larakitdev/demo:latest`. When the repository has a `DOKPLOY_DEPLOY_URL` secret, the
workflow then calls Dokploy's deploy webhook, so the server pulls the new image instead of building it.

### Without Docker

Build the frontend with `npm ci && npm run build`, which writes `public/build`, and the server with
`go build -o demo .`. Run it next to the `public` folder and an `.env` file:

```bash
APP_KEY=base64:...            # openssl rand -base64 32
APP_ENV=production
APP_URL=https://demo.example.com
DATABASE_URL=sqlite:demo.sqlite
SERVER_HOST=127.0.0.1
SERVER_PORT=8765
LARAKIT_DEMO_PROXIES=127.0.0.1
```

Run `./demo migrate` once, then `./demo serve` behind your web server, which also handles HTTPS. Set
`LARAKIT_DEMO_PROXIES` to the web server's address, such as `127.0.0.1`, so that the demo sees each visitor's own
address; otherwise every visitor shares one limit. Run one `serve` process: each process resets the data on its own.

## The code

- [`app/admin/`](app/admin): the panel, the dashboard, notifications, and one file per screen (`orders.go`, `products.go`, `categories.go`, `brands.go`, `reviews.go`, `coupons.go`, `posts.go`, `customers.go`, `team.go`), and the roles the demo starts with (`roles.go`).
- [`app/models/models.go`](app/models/models.go): the models and the input rules.
- [`app/seed.go`](app/seed.go): the migrations, the tables and a year of data.
- [`app/public.go`](app/public.go): the login page and what keeps the public demo safe.
- [`app/themes/`](app/themes): a small plugin with the theme button in the topbar.

MIT license. Laravel is a trademark of Laravel Holdings Inc. Larakit is an independent project.
