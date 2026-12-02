package proxy

import "encoding/binary"

// TLS 1.2 permits up to 2 KiB of record overhead. TLS 1.3 has a lower limit.
const maxTLSRecordPayload = (16 + 2) << 10

// Track record boundaries from the cleartext headers without buffering or decoding payloads.
type tlsRecordProgress struct {
	header      [5]byte
	headerBytes int
	remaining   int
	seenRecord  bool
	disabled    bool
}

func (r *tlsRecordProgress) observe(data []byte) {
	for len(data) > 0 && !r.disabled {
		if r.remaining > 0 {
			n := min(r.remaining, len(data))
			r.remaining -= n
			data = data[n:]
			continue
		}
		n := copy(r.header[r.headerBytes:], data)
		r.headerBytes += n
		data = data[n:]
		if r.headerBytes != len(r.header) {
			return
		}
		size := int(binary.BigEndian.Uint16(r.header[3:]))
		if r.header[0] < 20 || r.header[0] > 24 || r.header[1] != 3 || r.header[2] > 3 || size > maxTLSRecordPayload {
			r.disabled = true
			return
		}
		r.headerBytes = 0
		r.remaining = size
		r.seenRecord = true
	}
}

func (r *tlsRecordProgress) partial() bool {
	return r.seenRecord && !r.disabled && (r.remaining > 0 || r.headerBytes > 0)
}
