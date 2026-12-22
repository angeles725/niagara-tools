package box

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// httpStatus is a non-2xx answer (urllib's HTTPError): the caller maps code to its own error.
type httpStatus struct{ code int }

func (e *httpStatus) Error() string { return fmt.Sprintf("HTTP %d", e.code) }

// transportFailure is a urllib URLError/OSError/ValueError: text is str(exc).
type transportFailure struct{ text string }

func (e *transportFailure) Error() string { return e.text }

// failure words a Go transport error as str() of the exception urllib raises. Before the
// request is sent (connect, TLS, writing) urllib wraps the OSError in URLError, printed as
// "<urlopen error ...>"; while the answer is awaited or read the OSError surfaces bare.
func failure(err error, connecting bool) error {
	var errno syscall.Errno
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	text := ""
	switch {
	case errors.Is(err, os.ErrDeadlineExceeded) || isTimeout(err):
		text = "timed out"
	case errors.As(err, &dns):
		text = "[Errno -3] Temporary failure in name resolution"
		if dns.IsNotFound {
			text = "[Errno -2] Name or service not known"
		}
	case errors.As(err, &cert):
		text = "[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed: " + cert.Err.Error()
	case errors.As(err, &errno):
		text = fmt.Sprintf("[Errno %d] %s", int(errno), strerror.Text(errno))
	case !connecting && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)):
		return &transportFailure{"Remote end closed connection without response"}
	case strings.Contains(err.Error(), "malformed HTTP"):
		// http.client's BadStatusLine: no OSError, so urllib leaves it bare (box._invalid_http)
		return &transportFailure{"invalid HTTP answer (BadStatusLine)"}
	default:
		text = err.Error()
	}
	if connecting {
		return &transportFailure{"<urlopen error " + text + ">"}
	}
	return &transportFailure{text}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
