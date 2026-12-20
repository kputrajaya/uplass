# Uplass

Asset upload API, storage, and delivery for multiple apps.

## Creating an App

To use Uplass, create an app: hash the app secret, then insert the row into the `apps` table.

```sh
$ go run ./commands/hash_secret 'my-secret'
<hash result>
```

```sql
INSERT INTO apps (app_key, app_secret) VALUES ('my-key', '<hash result above>');
```

## Uploading a File

To upload a file, get an upload token first.

```py
url = 'https://uplass.dummy/token'
data = {'AppKey': app_key, 'AppSecret': app_secret}
response = requests.post(url, json=data)
token = response.text
```

Then, use the token to upload the file.

```py
url = 'https://uplass.dummy/upload'
data = {'token': token}
files = {'file': (uploaded.filename, uploaded.file.read(), uploaded.type)}
response = requests.post(url, data=data, files=files)
image_url = response.text
```

## Accepted file types

Only the extension is validated; the request is rejected with `400` otherwise.
Uploads are not scanned.

| Kind | Extensions |
| --- | --- |
| Image | `.png` `.jpg` `.jpeg` `.gif` `.webp` `.avif` `.heic` `.svg` |
| Video | `.mp4` `.webm` |
| Audio | `.mp3` `.ogg` `.wav` |
| Text | `.txt` `.md` `.yaml` `.yml` `.toml` `.json` `.csv` `.ini` `.conf` `.log` `.xml` |
| Document | `.pdf` |

Uplass stores the file as given and does not scan, transform, or set
`Content-Disposition` on it. Serving policy is the caller's: if you accept
`.svg` or `.xml`, configure your asset host or app to deliver those as
attachments (or with a restrictive CSP).

The stored `Content-Type` comes from the extension: `image/*`, `video/*`,
`audio/*`, `application/json`, `application/yaml`, `application/pdf`,
`text/markdown`, `text/csv`, `text/plain` for the rest.

## Built With

- [Go Fiber](https://gofiber.io/)
- [GORM](https://gorm.io/index.html)
- [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)
