# ua

A small Go user-agent parser built for bot detection rather than analytics. It tells you
which engine a client claims to be (Chromium, Gecko or WebKit), the browser, version, OS
and whether it is mobile, then checks that the request headers match that claim.

Built for [Bebbanburg](https://github.com/bebbanburg/bebbanburg), self-hosted bot
protection, and usable on its own. Pairs with
[fingerprint](https://github.com/bebbanburg/fingerprint): TLS and HTTP/2 fingerprints
identify the engine, not the brand, so `Family` is what a connection should look like.

```
go get github.com/bebbanburg/ua
```

## Usage

```go
in := ua.Parse(r.UserAgent())
fmt.Println(in.Family, in.Browser, in.Major, in.OS, in.Mobile)
// webkit chrome 142 iOS true   (Chrome on iPhone runs WebKit)

// A Windows Chrome 142 UA whose client hints claim Chrome 120 on macOS:
for _, reason := range ua.CheckHeaders(in, r.Header) {
	fmt.Println(reason)
}
// hdr-no-accept-language
// hdr-ch-ua-version            Sec-CH-UA says 120, the UA says 142
// hdr-ch-ua-platform           Sec-CH-UA-Platform says macOS, the UA says Windows
// hdr-no-sec-fetch
```

| Function | Returns |
|---|---|
| `Parse(s)` | `Info`: family, browser, browser version, engine version for Chromium forks, OS, mobile |
| `CheckHeaders(info, h)` | Reasons the headers don't fit the claimed browser: missing Accept, Accept-Language or gzip, client hints that disagree on version, platform or mobile, missing Sec-Fetch-* |
| `LooksLikeCrawlerUA(s)` | Whether the UA uses the `(compatible; Foobot/1.0; +http://...)` crawler convention |
| `SendsFetchMetadata(info)` | Whether that browser version sends Sec-Fetch-* headers |

## Tests

Checked against 385 labeled user agents from
[Matomo device-detector](https://github.com/matomo-org/device-detector) 6.5.2.
`go run ./tools/uacorpus` rebuilds that set. The fixtures are LGPL-3.0-or-later test
data and are not compiled into the package; the license is in `testdata/LICENSE.matomo`.

## License

MIT
