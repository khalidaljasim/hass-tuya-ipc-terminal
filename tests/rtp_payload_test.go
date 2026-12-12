package rtsp

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"github.com/pion/rtp"
)

func TestForwardVideoPayloadType(t *testing.T) {
	cases := []struct {
		name   string
		pt     uint8
		marker bool
	}{
		{"camera_type_without_marker", 95, false},
		{"camera_type_with_marker", 95, true},
		{"already_matching_type", 96, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writer, reader := net.Pipe()
			defer writer.Close()
			defer reader.Close()
			if err := writer.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if err := reader.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
				t.Fatal(err)
			}

			forwarder := NewRTPForwarder()
			if err := forwarder.AddTCPClient("payload-test", writer, 0, 2, 4); err != nil {
				t.Fatal(err)
			}
			packet := &rtp.Packet{
				Header: rtp.Header{
					Version:        2,
					Marker:         tc.marker,
					PayloadType:    tc.pt,
					SequenceNumber: 1234,
					Timestamp:      90000,
					SSRC:           42,
					CSRC:           []uint32{123},
				},
				Payload: []byte{0x26, 0x01, 0x02, 0x03},
			}
			before, err := packet.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				forwarder.ForwardVideoPacket(packet)
			}()

			header := make([]byte, 4)
			if _, err := io.ReadFull(reader, header); err != nil {
				t.Fatal(err)
			}
			if header[0] != '$' || header[1] != 0 {
				t.Fatalf("unexpected interleaved framing: %v", header)
			}
			body := make([]byte, int(binary.BigEndian.Uint16(header[2:])))
			if _, err := io.ReadFull(reader, body); err != nil {
				t.Fatal(err)
			}
			<-done
			want := append([]byte(nil), before...)
			want[1] = (want[1] & 0x80) | 96
			if !bytes.Equal(body, want) {
				t.Fatal("forwarded packet changed beyond the advertised payload type")
			}
			after, err := packet.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("forwarding mutated the incoming WebRTC packet")
			}
		})
	}
}
