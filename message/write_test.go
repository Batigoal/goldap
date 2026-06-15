package message

import (
	"reflect"
	"testing"
)

func TestWriteLDAPMessage(t *testing.T) {

	var testData = getLDAPMessageTestData()
	for i, test := range testData {
		bytes, err := test.out.Write()
		if err != nil {
			t.Errorf("#%d error at offset %d (%s): %s\nEXPECTED BYTES: %#v\nWRITTEN BYTES: %#v\n", i, test.bytes.offset, test.bytes.DumpCurrentBytes(), err, test.bytes.getBytes(), bytes.getBytes())
		} else if !reflect.DeepEqual(bytes.getBytes(), test.bytes.getBytes()) {
			t.Errorf("#%d:\nGOT:\n%#+v\nEXPECTED:\n%#+v", i, bytes.getBytes(), test.bytes.getBytes())
		}
	}
}

func TestWriteLDAPMessage_MessageID128RoundTrip(t *testing.T) {
	out := LDAPMessage{
		messageID:  MessageID(128),
		protocolOp: UnbindRequest{},
	}

	wire, err := out.Write()
	if err != nil {
		t.Fatalf("unexpected write error: %s", err)
	}

	in := Bytes{offset: 0, bytes: wire.getBytes()}
	decoded, err := ReadLDAPMessage(&in)
	if err != nil {
		t.Fatalf("unexpected read error: %s", err)
	}

	if got := decoded.MessageID().Int(); got != 128 {
		t.Fatalf("wrong messageID after round-trip: got %d, expected 128", got)
	}
}
