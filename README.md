# cors

Which other sites may call your web server from a browser, for [BinX](https://binx-lang.org). It's what `config/cors.php` is in Laravel.

A browser doesn't let a page of `https://app.example.com` read the answers of `https://api.example.com`, unless the API says that it may. This package says it.

```binx
import cors
import http

fn main() -> ! {
  let app = http.routes().get("/menu", menu).post("/orders", new_order)

  let x = cors.allow(["https://app.example.com"])
  http.serve(8080, x.over(app.answer))
}
```

- **All answers have it**: 404s, failures, and routes that need a login. Without that, the page would only learn "CORS error".
- **Preflights are answered** (the browser's question before a `DELETE` or JSON), before any login.
- **Caches don't mix sites up**: `Vary` is always right, and joins what your routes say.
- **What can't be safe is refused** when the program starts, with the reason: any site together with cookies, `https://*example.com`, which is also `evil-example.com`, the origin `null`.
- **Checked against others**: 864 calls in a real Chrome, and 3,000 random cases with the answers of Go's `rs/cors`.

## Installing

```sh
binx add github.com/binx-packages/cors
binx allow cors
```

It imports `http`, which counts as using the network: that is what `binx allow` allows. It opens no connection itself.

[`examples/shop.bx`](examples/shop.bx) is a whole program.

## Contents

- [Origins](#origins)
- [Cookies and logins](#cookies-and-logins)
- [Settings](#settings)
- [Only some addresses](#only-some-addresses)
- [`over` and `protect`](#over-and-protect)
- [When it doesn't work](#when-it-doesnt-work)
- [From Laravel](#from-laravel)
- [Compared with Go, Rust and Laravel](#compared-with-go-rust-and-laravel)
- [Speed](#speed)
- [Limits](#limits)
- [Tests](#tests)
- [License](#license)

## Origins

An origin is a scheme, a host and perhaps a port. No path, and no `/` at the end.

| | |
|---|---|
| `"https://app.example.com"` | This one |
| `"https://*.example.com"` | Every name under it, `a.b.example.com` too. Not `https://example.com` itself |
| `"https://shop-*.example.com"` | `shop-laval`, `shop-gaspe`: letters, digits and hyphens, no dot |
| `"http://localhost:*"` | Any port |
| `any_origin: true` | Every site there is, for what everybody may read |
| `test: fn(req, origin) => ...` | Your function decides, for what's in a database |

These are refused, each with a message that says why:

| | |
|---|---|
| `"https://*example.com"` | It's also `https://evil-example.com` |
| `"https://*.com"`, `"https://*.co.uk"`, `"https://*.github.io"`, `"https://*.s3.amazonaws.com"` | Anybody can get a name there |
| `"null"` | Every sandboxed frame has that origin, whoever wrote it. `test` never gets it either |
| `"*"` | Say it with `any_origin: true` |
| `"app.example.com"`, `"https://app.example.com/"` | No browser writes an origin so: the rule would never fit |
| `"http://app.example.com"` with cookies or a private network | Anybody on the same Wi-Fi can change a page that comes over plain http. localhost may; `http_origins: true` allows the others |

With `test`, name the headers that the function reads, for caches:

```binx
let shops = cors.allow_with(cors.Settings(test: fn(req, origin) => is_shop(req, origin), vary: ["X-Shop"]))
```

**Don't answer `true` to everything there with `credentials`**: then every site may act as your visitors. The package can't see what your function does.

## Cookies and logins

```binx
let x = cors.allow_with(cors.Settings(
  origins: ["https://app.example.com"],
  methods: ["GET", "POST", "PUT", "DELETE"],
  credentials: true,
))
```

The page has to ask for it too: `fetch(address, {credentials: "include"})`. A cookie that goes to another site also needs `same_site: http.AnySite` in its `http.Cookie`; between `app.example.com` and `api.example.com` it doesn't.

A login in the header `Authorization` needs no `credentials`, but its name in `headers`.

## Settings

`cors.allow(origins)` is `cors.allow_with(cors.Settings(origins: origins))`.

| `cors.Settings` | | |
|---|---|---|
| `origins` | none | [The sites](#origins) |
| `any_origin` | `false` | Every site. Not with `credentials` nor `private_network` |
| `test` | none | A function for the sites that aren't in `origins` |
| `http_origins` | `false` | Sites on plain http, together with `credentials` or `private_network` |
| `methods` | `GET`, `HEAD`, `POST` | `"PUT"`, `"DELETE"`...; `"*"` is any |
| `headers` | `Accept`, `Content-Type`, `X-Requested-With` | What a page may send. `"*"` is any but `Authorization`, which the standard wants by its name: `["*", "Authorization"]` |
| `exposed` | none | Headers of your answers that a page may read, like `X-Total` |
| `credentials` | `false` | Cookies |
| `max_age` | 600 | For how many seconds a browser remembers a preflight: Firefox up to 86,400, Chrome up to 7,200. 0: not at all |
| `private_network` | `false` | A public site may call this server in a private network |
| `paths` | all | [Only some addresses](#only-some-addresses) |
| `vary` | none | More headers that the answers depend on |
| `status` | 204 | Of the answer to a preflight. Some very old browsers want 200 |
| `pass_on` | `false` | Preflights go on to your routes too, for those that answer `OPTIONS` themselves |

| A `cors.Cors` | |
|---|---|
| `over(app.answer)` | Around a whole server |
| `protect` | For `.around` |
| `refusal(req)` | Why a browser won't let the page have the answer, or `none` |

`cors.Method` has the methods: `cors.Put`, or `"PUT"` in quotes.

## Only some addresses

As `paths` in Laravel, with `*` for anything. Each can have rules of its own:

```binx
let all = cors.allow_with(cors.Settings(any_origin: true, paths: ["/menu", "/public/*"]))
let own = cors.allow_with(cors.Settings(origins: ["https://app.example.com"], credentials: true, paths: ["/account/*"]))

http.serve(8080, all.over(own.over(app.answer)))
```

## `over` and `protect`

`over` takes the function that answers, so it sees every request. It goes with the other ways to serve, too: `http.serve_tls(443, cert, key, x.over(app.answer))`.

`.around(x.protect)` works as with [throttle](https://github.com/binx-packages/throttle), but `http.Routes` runs what is around a route only when there is a route for the method. So preflights, 404s and 405s don't get there, unless you add a route for `OPTIONS`. **For a page that sends JSON or deletes something, use `over`.**

## When it doesn't work

The browser's console says which header it missed. A refused preflight is a 403 that says which part:

```sh
curl -i -X OPTIONS localhost:8080/orders -H 'Origin: https://app.example.com' -H 'Access-Control-Request-Method: DELETE'
```

```
HTTP/1.1 403 Forbidden

cors: this method isn't allowed
```

For your log, `x.refusal(req)` gives that text for any request.

## From Laravel

| `config/cors.php` | Here |
|---|---|
| `paths` | `paths`, with a `/` at the start |
| `allowed_methods` | `methods` |
| `allowed_origins` | `origins`; `['*']` is `any_origin: true` |
| `allowed_origins_patterns` | A `*` in `origins`, or `test` |
| `allowed_headers` | `headers` |
| `exposed_headers` | `exposed` |
| `max_age` | `max_age` |
| `supports_credentials` | `credentials` |

Laravel allows every site until you say otherwise; here nobody is allowed until you name them.

## Compared with Go, Rust and Laravel

[rs/cors](https://github.com/rs/cors) 1.11, [tower-http](https://crates.io/crates/tower-http) 0.7 and [fruitcake/php-cors](https://github.com/fruitcake/php-cors), which Laravel uses.

| | cors | rs/cors | tower-http | Laravel |
|---|---|---|---|---|
| Origins by name | yes | yes | yes | yes |
| With a `*` | whole names | any text | with a function | any text, or a regex |
| A function that decides | yes | yes | yes, async too | no |
| Methods, headers, exposed, credentials, max age | yes | yes | yes | yes |
| Private network | yes | yes | yes | no |
| Any site together with cookies | refused | sends what browsers refuse | stops the program | allowed: every site gets the cookies' answers |
| `https://*example.com` | refused | allowed | | allowed |
| The origin `null` | refused | allowed by name | allowed by name | allowed by name |
| `Vary` | what it depends on | always | always, can be set | what it depends on |
| Only some paths | yes | no | by route | yes |
| Preflights go on to the routes | can be set | can be set | no | no |
| Says why | in the 403, `refusal` | debug log | no | no |

## Speed

| Nanoseconds added to a request | cors | cors (tuned) | Go, rs/cors | Rust, tower-http |
|---|---|---|---|---|
| The site's own page (no `Origin`) | 396 | 396 | 93 | 367 |
| An allowed site | 502 | 502 | 159 | 544 |
| An allowed site, by a pattern | 587 | 586 | 172 | 544 |
| Another site | 494 | 494 | 146 | 415 |
| A preflight | 1930 | 1926 | 322 | 463 |

`bench/run.sh` measured this on an Apple M-series laptop with 8 cores, the best of 120 rounds, with other programs running (a load of 77). "Tuned" is `binx build --unchecked`. **This is slower than Go**, by a third of a microsecond for each request: `http` looks for a header in the text of the request each time, and here that is 300 of the 400 ns. Go's server has put all headers in a map before, which isn't in its numbers.

## Limits

- **It's no protection against other sites' forms.** A browser sends a plain `POST` to your server without asking, and only keeps the answer from the page. Against that there are `same_site` cookies and tokens.
- **It's no login.** Programs that aren't browsers don't care what these headers say.
- **`.around` alone doesn't get preflights**: [use `over`](#over-and-protect).
- **WebSockets** aren't in these rules of browsers: compare `req.header("Origin")` yourself.
- **The list of places where anybody gets a name** (`github.io`, `co.uk`) has the usual ones, not all 10,000 of [publicsuffix.org](https://publicsuffix.org).
- **Private networks**: Chrome is replacing this question to the server with one to the person (Local Network Access). The header does no harm there.
- **A page never learns why** it was refused: browsers don't tell it. You see it in the console.

## Tests

`./test.sh` runs 28 tests and requires every line of the package to run. Some of what they do:

- **Go**: 5,000 random settings and requests with the answers of rs/cors (`tools/go`). In 3,151 all eight headers are the same; the others are the two differences that `tests/go_test.bx` explains.
- **Chrome**: `tools/browser.sh` opens pages without a window, which make 864 calls with every method, header and login to six servers. What the browser lets through is what this package says, from an allowed site, another site and a frame with the origin `null`.
- **20,000 random origins** against patterns: whatever gets in is a name under `example.com`.

## License

[Apache License, Version 2.0](LICENSE)
