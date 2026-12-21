// Protocol parsing tests.
//
// This file checks how the client deals with SCP protocol messages it does
// not expect: records that are out of sequence, malformed, or otherwise
// different from what the client asked for. The client cannot assume the
// remote side always follows the protocol, so ParseResponse and Ack must
// return an error in these cases instead of panicking. The tests also check
// that well-formed records still parse correctly.
//
// These are regression tests for the fixes in commits
// fc377315e79a584118c901cdebb171fec5f7f092 and
// 2e9cb739fabd29ade7517de785839e8b54734e0d. If you change the response
// parsing in protocol.go, make sure these tests still pass.

package scp

import (
	"io"
	"strings"
	"testing"
)

// During an upload the client expects only a status reply to its C record,
// but the remote side may unexpectedly send a T record instead.
// checkResponse calls ParseResponse(r, nil), and the T path sends an Ack when
// no further data is buffered. Ack must return an error instead of panicking
// on a nil writer.
func TestParseResponseNilWriterOnTimeRecord(t *testing.T) {
	input := "T1234567890 0 1234567890 0\n"
	_, err := ParseResponse(strings.NewReader(input), nil)
	if err == nil {
		t.Fatalf("expected error when writer is nil on T record, got nil")
	}
}

// A C record may arrive malformed, with a permission field that is empty, the
// wrong length, or contains invalid digits. Parsing must return an error
// instead of panicking with a slice bounds out of range.
func TestParseResponseMalformedCreateRecord(t *testing.T) {
	cases := []string{
		"C 1 2\n",
		"C064 1 file.txt\n",
		"C00644 1 file.txt\n",
		"C9999 1 file.txt\n",
	}
	for _, input := range cases {
		_, err := ParseResponse(strings.NewReader(input), io.Discard)
		if err == nil {
			t.Errorf("expected error for malformed C record %q, got nil", input)
		}
	}
}

// Valid C records should still parse, both on their own and after a T record
// where the leading C byte of the following line is stripped before parsing.
func TestParseResponseValidRecords(t *testing.T) {
	res, err := ParseResponse(strings.NewReader("C0644 12 test.txt\n"), io.Discard)
	if err != nil {
		t.Fatalf("unexpected error on valid C record: %v", err)
	}
	if res.Permissions != 0644 || res.Size != 12 || res.Filename != "test.txt" {
		t.Fatalf("unexpected FileInfos: %+v", res)
	}

	resTime, err := ParseResponse(strings.NewReader("T1234567890 0 1234567890 0\nC0755 5 run.sh\n"), io.Discard)
	if err != nil {
		t.Fatalf("unexpected error on T+C record: %v", err)
	}
	if resTime.Permissions != 0755 || resTime.Size != 5 || resTime.Filename != "run.sh" {
		t.Fatalf("unexpected FileInfos after T record: %+v", resTime)
	}
}

// Ack with a nil writer must return an error rather than panic.
func TestAckNilWriter(t *testing.T) {
	if err := Ack(nil); err == nil {
		t.Fatalf("expected error from Ack(nil), got nil")
	}
}
