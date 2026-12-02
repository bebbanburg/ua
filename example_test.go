package ua_test

import (
	"fmt"
	"net/http"

	"github.com/bebbanburg/ua"
)

func ExampleParse() {
	in := ua.Parse("Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/142.0.7444.77 Mobile/15E148 Safari/604.1")
	fmt.Println(in.Family, in.Browser, in.Major, in.OS, in.Mobile)
	// Output: webkit chrome 142 iOS true
}

func ExampleCheckHeaders() {
	in := ua.Parse("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36")
	h := http.Header{}
	h.Set("Accept", "*/*")
	h.Set("Accept-Encoding", "gzip")
	h.Set("Sec-Ch-Ua", `"Chromium";v="120", "Google Chrome";v="120"`)
	h.Set("Sec-Ch-Ua-Platform", `"macOS"`)
	fmt.Println(ua.CheckHeaders(in, h))
	// Output: [hdr-no-accept-language hdr-ch-ua-version hdr-ch-ua-platform hdr-no-sec-fetch]
}
