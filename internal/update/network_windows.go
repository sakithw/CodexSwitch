package update

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var httpDLL = func() *syscall.LazyDLL {
	var path [32768]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
	if n == 0 || n >= uintptr(len(path)) {
		return nil
	}
	return syscall.NewLazyDLL(syscall.UTF16ToString(path[:]) + "\\winhttp.dll")
}()

//go:uintptrescapes
func call(name string, args ...uintptr) uintptr {
	r, _, _ := httpDLL.NewProc("WinHttp" + name).Call(args...)
	return r
}
func closeHTTP(h uintptr)   { call("CloseHandle", h) }
func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func destination(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 8192 || u.Scheme != "https" || u.User != nil || u.Fragment != "" || strings.ContainsAny(raw, "\\\r\n\x00") || strings.ContainsAny(u.Path, "\\\r\n\x00") {
		return nil, ErrResponse
	}
	switch u.Host {
	case "api.github.com":
		if raw != endpoint {
			return nil, ErrResponse
		}
	case "github.com":
		if !strings.HasPrefix(raw, History+"/download/") || strings.Contains(u.Path, "..") {
			return nil, ErrResponse
		}
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
	default:
		return nil, ErrResponse
	}
	return u, nil
}
func header(h, kind uintptr) string {
	buf := make([]uint16, 8192)
	n := uint32(len(buf) * 2)
	var name *uint16
	if kind == 65535 {
		name = wide("X-RateLimit-Reset")
	}
	if call("QueryHeaders", h, kind, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type limitError struct{ seconds int64 }

func (l limitError) Error() string { return ErrLimit.Error() }
func status(code int, retry, reset string) error {
	switch code {
	case 200:
		return nil
	case 403, 429:
		n, _ := strconv.ParseInt(retry, 10, 64)
		at, _ := strconv.ParseInt(reset, 10, 64)
		return limitError{min(int64(86400), max(60, n, at-time.Now().Unix()))}
	case 404, 401:
		return ErrUnavailable
	case 502, 503, 504:
		return ErrOffline
	default:
		return ErrResponse
	}
}

// Synchronous handles stay on one worker. Check cancellation between bounded calls.
func request(ctx context.Context, raw string, limit int, progress Progress) ([]byte, error) {
	if limit <= 0 || limit > MaxSize {
		return nil, ErrResponse
	}
	if httpDLL == nil || httpDLL.Load() != nil {
		return nil, ErrOffline
	}
	h := call("Open", uintptr(unsafe.Pointer(wide("CodexSwitch/"+Version))), 4, 0, 0, 0)
	if h == 0 {
		return nil, ErrOffline
	}
	defer closeHTTP(h)
	if call("SetTimeouts", h, 4000, 5000, 5000, 6000) == 0 {
		return nil, ErrOffline
	}
	for hop := 0; hop < 4; hop++ {
		if ctx.Err() != nil {
			return nil, ErrCancel
		}
		u, err := destination(raw)
		if err != nil {
			return nil, err
		}
		server := call("Connect", h, uintptr(unsafe.Pointer(wide(u.Host))), 443, 0)
		if server == 0 {
			return nil, ErrOffline
		}
		defer closeHTTP(server)
		req := call("OpenRequest", server, uintptr(unsafe.Pointer(wide("GET"))), uintptr(unsafe.Pointer(wide(u.RequestURI()))), 0, 0, 0, 0x00800000)
		if req == 0 {
			return nil, ErrOffline
		}
		defer closeHTTP(req)
		// No cookies, automatic redirects or authentication. Keep system TLS validation.
		disable := uint32(1 | 2 | 4)
		if call("SetOption", req, 63, uintptr(unsafe.Pointer(&disable)), 4) == 0 {
			return nil, ErrResponse
		}
		headers := "Accept: application/octet-stream\r\n"
		if raw == endpoint {
			headers = "Accept: application/vnd.github+json\r\nX-GitHub-Api-Version: 2026-03-10\r\n"
		}
		if call("SendRequest", req, uintptr(unsafe.Pointer(wide(headers))), uintptr(len(headers)), 0, 0, 0, 0) == 0 || call("ReceiveResponse", req, 0) == 0 {
			return nil, ErrOffline
		}
		code, _ := strconv.Atoi(header(req, 19))
		if code == 301 || code == 302 || code == 303 || code == 307 || code == 308 {
			if raw == endpoint {
				return nil, ErrResponse
			}
			raw = header(req, 33)
			continue
		}
		if e := status(code, header(req, 36), header(req, 65535)); e != nil {
			return nil, e
		}
		if n, e := strconv.Atoi(header(req, 5)); e == nil && (n < 0 || n > limit) {
			return nil, ErrVerify
		}
		b := make([]byte, limit+1)
		used := 0
		for used <= limit {
			if ctx.Err() != nil {
				return nil, ErrCancel
			}
			var n uint32
			if call("ReadData", req, uintptr(unsafe.Pointer(&b[used])), uintptr(min(65536, len(b)-used)), uintptr(unsafe.Pointer(&n))) == 0 {
				return nil, ErrOffline
			}
			if n == 0 {
				return b[:used], nil
			}
			used += int(n)
			if progress != nil && used <= limit {
				progress(used)
			}
		}
		return nil, ErrVerify
	}
	return nil, ErrResponse
}
