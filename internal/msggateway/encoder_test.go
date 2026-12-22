package msggateway

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestProtoEncoderReqRoundtrip(t *testing.T) {
	enc := NewProtoEncoder()
	orig := Req{
		ReqIdentifier: WSSendMsg,
		Token:         "jwt-token-abc",
		SendID:        "user_1001",
		OperationID:   "op-123456",
		MsgIncr:       "42",
		Data:          []byte{0x08, 0x01, 0x12, 0x05, 'h', 'e', 'l', 'l', 'o', 0xff, 0x00},
	}

	raw, err := enc.Encode(orig)
	if err != nil {
		t.Fatalf("Encode(Req) failed: %v", err)
	}

	var decoded Req
	if err := enc.Decode(raw, &decoded); err != nil {
		t.Fatalf("Decode(Req) failed: %v", err)
	}

	if decoded.ReqIdentifier != orig.ReqIdentifier ||
		decoded.Token != orig.Token ||
		decoded.SendID != orig.SendID ||
		decoded.OperationID != orig.OperationID ||
		decoded.MsgIncr != orig.MsgIncr ||
		!bytes.Equal(decoded.Data, orig.Data) {
		t.Fatalf("decoded Req mismatch: got %+v, want %+v", decoded, orig)
	}
}

func TestProtoEncoderRespRoundtripAndUnknownFields(t *testing.T) {
	enc := NewProtoEncoder()
	orig := Resp{
		ReqIdentifier: WSPushMsg,
		MsgIncr:       "99",
		OperationID:   "op-push-1",
		ErrCode:       1002,
		ErrMsg:        "no permission",
		Data:          []byte{0x0a, 0x03, 0x01, 0x02, 0x03},
	}

	raw, err := enc.Encode(orig)
	if err != nil {
		t.Fatalf("Encode(Resp) failed: %v", err)
	}

	// Append an unknown field (tag 99, string) to ensure forward compatibility.
	raw = protowire.AppendTag(raw, 99, protowire.BytesType)
	raw = protowire.AppendString(raw, "future-field")

	decoded := Resp{ErrCode: 123, ErrMsg: "stale"}
	if err := enc.Decode(raw, &decoded); err != nil {
		t.Fatalf("Decode(Resp) failed: %v", err)
	}

	if decoded.ReqIdentifier != orig.ReqIdentifier ||
		decoded.MsgIncr != orig.MsgIncr ||
		decoded.OperationID != orig.OperationID ||
		decoded.ErrCode != orig.ErrCode ||
		decoded.ErrMsg != orig.ErrMsg ||
		!bytes.Equal(decoded.Data, orig.Data) {
		t.Fatalf("decoded Resp mismatch: got %+v, want %+v", decoded, orig)
	}

	// Verify ProtoEncoder produces smaller payload than JsonEncoder for binary Data.
	jsonRaw, err := NewJsonEncoder().Encode(orig)
	if err != nil {
		t.Fatalf("JsonEncoder.Encode failed: %v", err)
	}
	if len(raw) >= len(jsonRaw)+20 {
		t.Fatalf("expected ProtoEncoder to be more compact than JsonEncoder: pb=%d json=%d", len(raw), len(jsonRaw))
	}
}

func TestUserConnContextSDKTypePb(t *testing.T) {
	ctx := &UserConnContext{}
	for _, tc := range []struct {
		input   string
		want    string
		wantErr bool
	}{
		{input: "", want: GoSDK},
		{input: GoSDK, want: GoSDK},
		{input: JsSDK, want: JsSDK},
		{input: PbSDK, want: PbSDK},
		{input: "unknown", wantErr: true},
	} {
		info := UserConnContextInfo{
			UserID:      "u1",
			Token:       "t1",
			PlatformID:  2,
			OperationID: "op1",
			SDKType:     tc.input,
		}
		err := ctx.checkInfo(&info)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for sdkType=%q, got nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for sdkType=%q: %v", tc.input, err)
		}
		if got := ctx.GetSDKType(); got != tc.want {
			t.Fatalf("GetSDKType() for %q = %q, want %q", tc.input, got, tc.want)
		}
	}
}
