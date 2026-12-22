// Copyright © 2023 OpenIM. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package msggateway

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/openimsdk/protocol/sdkws"
	"github.com/openimsdk/tools/errs"
	"google.golang.org/protobuf/proto"
)

type Encoder interface {
	Encode(data any) ([]byte, error)
	Decode(encodeData []byte, decodeData any) error
}

type GobEncoder struct{}

func NewGobEncoder() Encoder {
	return GobEncoder{}
}

func (g GobEncoder) Encode(data any) ([]byte, error) {
	var buff bytes.Buffer
	enc := gob.NewEncoder(&buff)
	if err := enc.Encode(data); err != nil {
		return nil, errs.WrapMsg(err, "GobEncoder.Encode failed", "action", "encode")
	}
	return buff.Bytes(), nil
}

func (g GobEncoder) Decode(encodeData []byte, decodeData any) error {
	buff := bytes.NewBuffer(encodeData)
	dec := gob.NewDecoder(buff)
	if err := dec.Decode(decodeData); err != nil {
		return errs.WrapMsg(err, "GobEncoder.Decode failed", "action", "decode")
	}
	return nil
}

type JsonEncoder struct{}

func NewJsonEncoder() Encoder {
	return JsonEncoder{}
}

func (g JsonEncoder) Encode(data any) ([]byte, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, errs.New("JsonEncoder.Encode failed", "action", "encode")
	}
	return b, nil
}

func (g JsonEncoder) Decode(encodeData []byte, decodeData any) error {
	err := json.Unmarshal(encodeData, decodeData)
	if err != nil {
		return errs.New("JsonEncoder.Decode failed", "action", "decode")
	}
	return nil
}

// ProtoEncoder encodes and decodes gateway Req/Resp envelopes using the
// generated sdkws.WsReq / sdkws.WsResp Protobuf types.
type ProtoEncoder struct{}

func NewProtoEncoder() Encoder {
	return ProtoEncoder{}
}

func (p ProtoEncoder) Encode(data any) ([]byte, error) {
	switch v := data.(type) {
	case Resp:
		return marshalRespProto(&v)
	case *Resp:
		if v == nil {
			return nil, nil
		}
		return marshalRespProto(v)
	case Req:
		return marshalReqProto(&v)
	case *Req:
		if v == nil {
			return nil, nil
		}
		return marshalReqProto(v)
	default:
		return nil, errs.Wrap(fmt.Errorf("ProtoEncoder.Encode unsupported type %T", data))
	}
}

func (p ProtoEncoder) Decode(encodeData []byte, decodeData any) error {
	switch v := decodeData.(type) {
	case *Req:
		if v == nil {
			return errs.Wrap(fmt.Errorf("ProtoEncoder.Decode nil *Req"))
		}
		var pb sdkws.WsReq
		if err := proto.Unmarshal(encodeData, &pb); err != nil {
			return errs.Wrap(err)
		}
		*v = Req{
			ReqIdentifier: pb.ReqIdentifier,
			Token:         pb.Token,
			SendID:        pb.SendID,
			OperationID:   pb.OperationID,
			MsgIncr:       pb.MsgIncr,
			Data:          pb.Data,
		}
		return nil
	case *Resp:
		if v == nil {
			return errs.Wrap(fmt.Errorf("ProtoEncoder.Decode nil *Resp"))
		}
		var pb sdkws.WsResp
		if err := proto.Unmarshal(encodeData, &pb); err != nil {
			return errs.Wrap(err)
		}
		*v = Resp{
			ReqIdentifier: pb.ReqIdentifier,
			MsgIncr:       pb.MsgIncr,
			OperationID:   pb.OperationID,
			ErrCode:       int(pb.ErrCode),
			ErrMsg:        pb.ErrMsg,
			Data:          pb.Data,
		}
		return nil
	default:
		return errs.Wrap(fmt.Errorf("ProtoEncoder.Decode unsupported type %T", decodeData))
	}
}

func marshalReqProto(r *Req) ([]byte, error) {
	b, err := proto.Marshal(&sdkws.WsReq{
		ReqIdentifier: r.ReqIdentifier,
		Token:         r.Token,
		SendID:        r.SendID,
		OperationID:   r.OperationID,
		MsgIncr:       r.MsgIncr,
		Data:          r.Data,
	})
	return b, errs.Wrap(err)
}

func marshalRespProto(r *Resp) ([]byte, error) {
	b, err := proto.Marshal(&sdkws.WsResp{
		ReqIdentifier: r.ReqIdentifier,
		MsgIncr:       r.MsgIncr,
		OperationID:   r.OperationID,
		ErrCode:       int32(r.ErrCode),
		ErrMsg:        r.ErrMsg,
		Data:          r.Data,
	})
	return b, errs.Wrap(err)
}
