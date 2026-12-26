package transport

import "github.com/quic-go/quic-go"

func Abort(s Stream) {
	if w, ok := s.(interface{ CancelWrite(quic.StreamErrorCode) }); ok {
		w.CancelWrite(1)
	}
}
