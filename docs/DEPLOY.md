# Hosting for free

Render runs the API, Supabase holds the database and the photos.

| | Free limit to know about |
|---|---|
| Render web service | Sleeps after 15 minutes without traffic; the next request takes about a minute |
| Supabase | 1 GB of photos; the project pauses after about a week with little activity |

## 1. Supabase
1. Create a project in the Singapore region. Keep the database password.
2. SQL Editor: run `docs/supabase.sql` once.
3. Storage: create a **private** bucket named `bijakbudget`.
4. Storage > S3 configuration: create an access key. Note the endpoint, region, key id and secret.
5. Connect > **Session pooler**: note the host and user (`postgres.<project>`). The direct host is
   IPv6 only on the free plan.

## 2. Render
1. Push this repository to GitHub, then New > Blueprint and select it. `render.yaml` does the rest.
2. Fill in the values it asks for:

| Variable | Value |
|---|---|
| `DB_HOST`, `DB_USER`, `DB_PASSWORD` | From the session pooler |
| `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | From the S3 configuration |
| `GOOGLE_CLIENT_ID` | Same as in your local `.env` |

3. Open `https://<service>.onrender.com/ping`. It answers `pong`.

## 3. The app
### Android
```bash
flutter build apk --release --dart-define=API_URL=https://<service>.onrender.com
```

### iPhone and computers: the web app
GitHub Pages serves it for free and it never sleeps. In the app repository on GitHub:
1. Settings > Pages > Source: **GitHub Actions**.
2. Settings > Secrets and variables > Actions > Variables: add `API_URL` with the Render address.
3. Merge into `master`. The "Web app" workflow publishes to
   `https://doteneff.github.io/bijakbudget-app/`. Another address must also go in `CORS_ORIGINS`.
4. On the iPhone, open it in Safari, then Share > Add to Home Screen, and sign in from the icon.

Google and Yahoo sign-in in a browser also need `doteneff.github.io` under Firebase console >
Authentication > Settings > Authorized domains, with that provider enabled. Email and password
need neither.

## Sharing a budget
One person opens Profil > Keluarga and creates the family, then shares the invite code. The other
enters it on the same screen. Both then switch to the family book; personal books stay private.

## Sending codes by email (required)
Registering and resetting a password send a 6-digit code by email. Without this step nobody can
register with an email and password or reset one; signing in still works, also with Google or Yahoo. Render's free plan blocks SMTP ports 25, 465 and 587, so use a provider
that also offers 2525, such as Brevo (free, 300 emails a day):

1. Create a Brevo account, add the address the codes should come from as a sender, and confirm it.
2. In Brevo, create an SMTP key.
3. In Render, under the service's Environment, add:

| Key | Value |
|---|---|
| `SMTP_HOST` | `smtp-relay.brevo.com` |
| `SMTP_PORT` | `2525` |
| `SMTP_USER` | the SMTP login Brevo shows |
| `SMTP_PASS` | the SMTP key |
| `SMTP_FROM` | the confirmed sender address (not the SMTP login) |

A free address such as Gmail as the sender can land in spam; check there first.
