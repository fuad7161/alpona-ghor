# আলপনা ঘর (Alpona Ghor)

The shop and its admin portal in one Go program. Pages are Go templates with htmx, content is in PostgreSQL on Supabase, and photos and video are in a private Backblaze B2 bucket.

## Start it
You need Go 1.25+ and Docker.

1. Create a project on supabase.com, then `cp .env.example .env` and fill it in. For `DATABASE_URL`, press **Connect** in Supabase and copy the **Session pooler** address (port 5432), adding `?sslmode=require`.
2. `make import`: first time only. Fills the empty database and uploads the site's pictures.
3. `make run`, then open http://localhost:8084. The admin is at http://localhost:8084/admin.

Log in with `ADMIN_TOKEN` from `.env`, then choose your own password under **Password**. After that the token no longer works. Forgot it? `make reset-password`.

## What the admin can change
| Page | What |
|---|---|
| Products | Details, prices, stock, photos, video, order |
| Collections | Names, pictures, descriptions, order |
| Hero slides | The big pictures at the top of the home page |
| Shop & contact | Name, phone, WhatsApp, Facebook, delivery note, website address |
| Logo & colours | Logos, icons, site colours |
| Home page | Every text, the video and GIF, and which sections show |
| Menu & footer | Links and texts |
| Shop & product pages | Buttons, badges, order messages |
| Google & sharing | Titles, descriptions, preview picture |

Changes show on the next page view. A few small labels (such as "সাইজ" and "পরিমাণ") are in `templates/shop/`.

## Where things are
| Path | What |
|---|---|
| `main.go` | Start-up and addresses |
| `shop.go`, `templates/shop/` | Storefront |
| `admin.go`, `auth.go`, `templates/admin/` | Admin portal and login |
| `settings.go` | Every setting and its default. Add a line here to add a setting |
| `db.go`, `migrations/` | Database. To change tables, add a new numbered file |
| `media.go`, `storage.go` | Uploads, Backblaze, local copies in `cache/` |
| `static/` | CSS, JavaScript, logos |
| `seed/`, `import.go` | Starting content, used only by `make import` |

`make test` runs the tests in a local Docker database, never in Supabase.

## Put it online
On a server with Docker: copy the project and `.env`, then
```bash
make up
docker compose run --rm app /alpona-ghor import   # only for a new, empty database
```
- It listens on `127.0.0.1:8084`. Put HTTPS in front (Caddy, nginx or Cloudflare Tunnel) and pass on the `Host` and `X-Forwarded-Proto` headers.
- Set the website address in **Shop & contact**. `sitemap.xml` and `robots.txt` are made automatically.
- The database holds all your content, so back it up. Check which backups your Supabase plan includes. The photos are in Backblaze.
- A new server with an empty database starts from `seed/`, not from your later edits. Use the same `DATABASE_URL` to keep those.
